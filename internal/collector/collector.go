package collector

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/containerd/errdefs"
	"github.com/davidborzek/docker-exporter/internal/clock"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

// DefaultTimeout bounds a whole scrape, so a hanging Docker API cannot block
// scrapes (and leak goroutines) forever.
const DefaultTimeout = 10 * time.Second

type DockerCollector struct {
	ignoreLabel        string
	client             *client.Client
	clock              clock.Clock
	containerLabelKeys []string
	timeout            time.Duration
	scrapeErrors       atomic.Uint64
}

func NewDockerCollector(clk clock.Clock, ignoreLabel string, containerLabels []string) (*DockerCollector, error) {
	client, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}

	return NewWithClient(client, clk, ignoreLabel, containerLabels), nil
}

func NewWithClient(client *client.Client, clk clock.Clock, ignoreLabel string, containerLabels []string) *DockerCollector {
	keys := make([]string, 0, len(containerLabels))
	for _, k := range containerLabels {
		if k = strings.TrimSpace(k); k != "" {
			keys = append(keys, k)
		}
	}

	return &DockerCollector{
		client:             client,
		clock:              clk,
		ignoreLabel:        ignoreLabel,
		containerLabelKeys: keys,
		timeout:            DefaultTimeout,
	}
}

// SetTimeout sets the deadline for one scrape. Values <= 0 keep the default.
func (c *DockerCollector) SetTimeout(timeout time.Duration) {
	if timeout > 0 {
		c.timeout = timeout
	}
}

// Package constants, usable where a parameter named "container" shadows the package.
const (
	noHealthcheck = container.NoHealthcheck
	stateRunning  = container.StateRunning
)

func (c *DockerCollector) Describe(_ chan<- *prometheus.Desc) {}

func (c *DockerCollector) Collect(ch chan<- prometheus.Metric) {
	now := c.clock.Now()

	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	containers, err := c.client.ContainerList(
		ctx,
		client.ContainerListOptions{
			All: true,
		},
	)

	if err != nil {
		log.WithError(err).
			Error("failed to fetch container list")
		c.scrapeErrors.Add(1)

	} else {
		var wg sync.WaitGroup

		for _, container := range containers.Items {
			wg.Add(1)
			go c.collectContainerMetrics(ctx, container, ch, &wg)
		}

		wg.Wait()
	}

	c.collectScrapeErrors(ch)

	scrapeSeconds := c.clock.Since(now).Seconds()
	ch <- prometheus.MustNewConstMetric(scrapeDurationSeconds,
		prometheus.GaugeValue,
		scrapeSeconds,
	)

	// Deprecated.
	ch <- prometheus.MustNewConstMetric(scrapeDuration,
		prometheus.GaugeValue,
		scrapeSeconds,
	)
}

func (c *DockerCollector) collectContainerMetrics(ctx context.Context, container container.Summary, ch chan<- prometheus.Metric, wg *sync.WaitGroup) {
	defer wg.Done()

	if c.isContainerIgnored(container) {
		return
	}

	name := containerName(container)
	result, err := c.client.ContainerInspect(ctx, container.ID, client.ContainerInspectOptions{})
	if err != nil {
		// Removed between list and inspect: not an error.
		if errdefs.IsNotFound(err) {
			return
		}
		log.WithError(err).WithField("id", container.ID).
			Error("error inspecting container")
		c.scrapeErrors.Add(1)
		return
	}
	inspect := result.Container
	if inspect.State == nil || inspect.Config == nil {
		log.WithField("id", container.ID).Error("incomplete inspect response")
		c.scrapeErrors.Add(1)
		return
	}

	ch <- prometheus.MustNewConstMetric(containerInfo,
		prometheus.GaugeValue,
		1,
		name,
		inspect.Config.Image,
		inspect.Image,
	)

	c.collectContainerLabels(ch, name, container)

	ch <- prometheus.MustNewConstMetric(
		containerStateMetric, prometheus.GaugeValue, 1, name, string(container.State),
	)

	// Lifecycle/status (from inspect, available for every state — emitted before
	// the running-only block so stopped/restarting containers are still covered).
	ch <- prometheus.MustNewConstMetric(
		containerExitCode, prometheus.GaugeValue, float64(inspect.State.ExitCode), name,
	)

	ch <- prometheus.MustNewConstMetric(
		containerRestartsTotal, prometheus.CounterValue, float64(inspect.RestartCount), name,
	)

	health := noHealthcheck
	if inspect.State.Health != nil {
		health = inspect.State.Health.Status
	}
	ch <- prometheus.MustNewConstMetric(
		containerHealth, prometheus.GaugeValue, 1, name, string(health),
	)

	if container.State != stateRunning {
		return
	}

	uptime := c.calculateUptime(inspect)
	ch <- prometheus.MustNewConstMetric(containerUptimeSeconds,
		prometheus.GaugeValue,
		uptime,
		name,
	)

	// Deprecated.
	ch <- prometheus.MustNewConstMetric(containerUptime,
		prometheus.GaugeValue,
		uptime,
		name,
	)

	stats, err := c.containerStats(ctx, container.ID)
	if err != nil {
		if errdefs.IsNotFound(err) {
			return
		}
		log.WithError(err).WithField("id", container.ID).
			Error("error getting stats for container")
		c.scrapeErrors.Add(1)
		return
	}

	c.cpuMetrics(ch, name, stats)
	c.memoryMetrics(ch, name, stats)
	c.networkMetrics(ch, name, stats)
	c.blockIOMetrics(ch, name, stats)
	c.pidsMetrics(ch, name, stats)
}

func (c *DockerCollector) cpuMetrics(ch chan<- prometheus.Metric, name string, stats *container.StatsResponse) {
	onlineCPUs := getOnlineCPUs(stats)

	ch <- prometheus.MustNewConstMetric(cpuUsageSecondsTotal,
		prometheus.CounterValue,
		float64(stats.CPUStats.CPUUsage.TotalUsage)/1e9,
		name,
	)

	ch <- prometheus.MustNewConstMetric(cpuOnlineCPUs,
		prometheus.GaugeValue,
		onlineCPUs,
		name,
	)

	// Deprecated.
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage) - float64(stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage) - float64(stats.PreCPUStats.SystemUsage)
	cpuPercent := 0.0
	if systemDelta > 0.0 && cpuDelta > 0.0 {
		cpuPercent = (cpuDelta / systemDelta) * onlineCPUs * 100.0
	}
	ch <- prometheus.MustNewConstMetric(cpuUsagePercentage,
		prometheus.GaugeValue,
		cpuPercent,
		name,
	)
}

func (c *DockerCollector) memoryMetrics(ch chan<- prometheus.Metric, name string, stats *container.StatsResponse) {
	mem := calculateMemUsageUnixNoCache(stats.MemoryStats)
	memLimit := float64(stats.MemoryStats.Limit)

	memRatio := 0.0
	if memLimit > 0 {
		memRatio = mem / memLimit
	}

	ch <- prometheus.MustNewConstMetric(memoryLimitBytes,
		prometheus.GaugeValue,
		memLimit,
		name,
	)

	ch <- prometheus.MustNewConstMetric(memoryUsageBytes,
		prometheus.GaugeValue,
		mem,
		name,
	)

	ch <- prometheus.MustNewConstMetric(memoryUsageRatio,
		prometheus.GaugeValue,
		memRatio,
		name,
	)

	// Deprecated.
	ch <- prometheus.MustNewConstMetric(memoryTotalBytes,
		prometheus.GaugeValue,
		memLimit,
		name,
	)

	ch <- prometheus.MustNewConstMetric(memoryUsagePercentage,
		prometheus.GaugeValue,
		memRatio*100.0,
		name,
	)
}

func (c *DockerCollector) networkMetrics(ch chan<- prometheus.Metric, name string, stats *container.StatsResponse) {
	for networkName, network := range stats.Networks {
		ch <- prometheus.MustNewConstMetric(networkReceiveBytesTotal,
			prometheus.CounterValue, float64(network.RxBytes), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkReceivePacketsTotal,
			prometheus.CounterValue, float64(network.RxPackets), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkReceivePacketsDroppedTotal,
			prometheus.CounterValue, float64(network.RxDropped), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkReceiveErrorsTotal,
			prometheus.CounterValue, float64(network.RxErrors), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTransmitBytesTotal,
			prometheus.CounterValue, float64(network.TxBytes), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTransmitPacketsTotal,
			prometheus.CounterValue, float64(network.TxPackets), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTransmitPacketsDroppedTotal,
			prometheus.CounterValue, float64(network.TxDropped), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTransmitErrorsTotal,
			prometheus.CounterValue, float64(network.TxErrors), name, networkName)

		// Deprecated.
		ch <- prometheus.MustNewConstMetric(networkRxBytes,
			prometheus.GaugeValue, float64(network.RxBytes), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkRxPackets,
			prometheus.GaugeValue, float64(network.RxPackets), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkRxDroppedPackets,
			prometheus.GaugeValue, float64(network.RxDropped), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkRxErrors,
			prometheus.GaugeValue, float64(network.RxErrors), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTxBytes,
			prometheus.GaugeValue, float64(network.TxBytes), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTxPackets,
			prometheus.GaugeValue, float64(network.TxPackets), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTxDroppedPackets,
			prometheus.GaugeValue, float64(network.TxDropped), name, networkName)
		ch <- prometheus.MustNewConstMetric(networkTxErrors,
			prometheus.GaugeValue, float64(network.TxErrors), name, networkName)
	}
}

func (c *DockerCollector) blockIOMetrics(ch chan<- prometheus.Metric, name string, stats *container.StatsResponse) {
	var blkRead, blkWrite uint64
	for _, bioEntry := range stats.BlkioStats.IoServiceBytesRecursive {
		if len(bioEntry.Op) == 0 {
			continue
		}
		switch bioEntry.Op[0] {
		case 'r', 'R':
			blkRead = blkRead + bioEntry.Value
		case 'w', 'W':
			blkWrite = blkWrite + bioEntry.Value
		}
	}

	ch <- prometheus.MustNewConstMetric(fsReadsBytesTotal,
		prometheus.CounterValue, float64(blkRead), name)
	ch <- prometheus.MustNewConstMetric(fsWritesBytesTotal,
		prometheus.CounterValue, float64(blkWrite), name)

	// Deprecated.
	ch <- prometheus.MustNewConstMetric(blockIOReadBytes,
		prometheus.GaugeValue, float64(blkRead), name)
	ch <- prometheus.MustNewConstMetric(blockIOWriteBytes,
		prometheus.GaugeValue, float64(blkWrite), name)
}

func (c *DockerCollector) pidsMetrics(ch chan<- prometheus.Metric, name string, stats *container.StatsResponse) {
	ch <- prometheus.MustNewConstMetric(pidsCurrent,
		prometheus.GaugeValue,
		float64(stats.PidsStats.Current),
		name,
	)
}

// containerStats gets the stats of a single containers.
func (c *DockerCollector) containerStats(ctx context.Context, containerID string) (*container.StatsResponse, error) {
	// The previous sample populates PreCPUStats, needed for the deprecated CPU percentage.
	r, err := c.client.ContainerStats(ctx, containerID, client.ContainerStatsOptions{Stream: false, IncludePreviousSample: true})
	if err != nil {
		return nil, err
	}

	defer func() { _ = r.Body.Close() }()

	var stats container.StatsResponse
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&stats); err != nil {
		return nil, err
	}

	return &stats, err
}

func (c *DockerCollector) calculateUptime(container container.InspectResponse) float64 {
	startTime, err := c.clock.Parse(time.RFC3339Nano, container.State.StartedAt)
	if err != nil {
		return 0
	}

	return c.clock.Since(startTime).Seconds()
}

func (c *DockerCollector) isContainerIgnored(container container.Summary) bool {
	ignore, ok := container.Labels[c.ignoreLabel]
	if !ok {
		return false
	}

	b, err := strconv.ParseBool(ignore)
	if err != nil {
		return false
	}

	return b
}

// collectScrapeErrors emits the cumulative number of scrape errors exactly once
// per scrape. (Emitting a constant 1 per error produced duplicate series and
// made the whole scrape fail as soon as two errors happened in one scrape.)
func (c *DockerCollector) collectScrapeErrors(ch chan<- prometheus.Metric) {
	errors := float64(c.scrapeErrors.Load())
	ch <- prometheus.MustNewConstMetric(scrapeErrorsTotal, prometheus.CounterValue, errors)
	// Deprecated.
	ch <- prometheus.MustNewConstMetric(scrapeErrors, prometheus.CounterValue, errors)
}

func calculateMemUsageUnixNoCache(mem container.MemoryStats) float64 {
	if v, isCgroup1 := mem.Stats["total_inactive_file"]; isCgroup1 && v < mem.Usage {
		return float64(mem.Usage - v)
	}
	if v := mem.Stats["inactive_file"]; v < mem.Usage {
		return float64(mem.Usage - v)
	}
	return float64(mem.Usage)
}

// containerName returns the first name of a container
// without the leading slash.
func containerName(c container.Summary) string {
	if len(c.Names) == 0 {
		return ""
	}

	return strings.TrimLeft(c.Names[0], "/")
}

// getOnlineCPUs returns the number of online CPUs.
func getOnlineCPUs(stats *container.StatsResponse) float64 {
	onlineCPUs := float64(stats.CPUStats.OnlineCPUs)

	if onlineCPUs == 0.0 {
		onlineCPUs = float64(len(stats.CPUStats.CPUUsage.PercpuUsage))
	}

	return onlineCPUs
}
