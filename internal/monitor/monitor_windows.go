// Package monitor 只在投屏期间统计主程序和当前播放进程，不采集其他应用的内容或名称。
package monitor

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var memInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")
var memoryStatus = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")
var pdh = windows.NewLazySystemDLL("pdh.dll")
var queryOpen = pdh.NewProc("PdhOpenQueryW")
var addCounter = pdh.NewProc("PdhAddEnglishCounterW")
var collect = pdh.NewProc("PdhCollectQueryData")
var formatted = pdh.NewProc("PdhGetFormattedCounterArrayW")
var queryClose = pdh.NewProc("PdhCloseQuery")

type memory struct {
	Size, Faults                                                                           uint32
	Peak, Working, PoolPeak, Pool, NonpagedPeak, Nonpaged, Pagefile, PagefilePeak, Private uintptr
}
type item struct {
	Name   *uint16
	Status uint32
	_      uint32
	Value  float64
}
type Usage struct {
	CPU, MiB, TotalMiB, GPU float64
	CPUOK, MemoryOK, GPUOK  bool
}
type Collector struct {
	pid            uint32
	totalMiB       float64
	last           uint64
	at             time.Time
	query, counter uintptr
	storage        []uint64
	init           bool
}

func New() *Collector { return &Collector{} }

// 与 MEMORYSTATUSEX 布局一致。容量用 Windows 实际可用的物理内存总量，
// 不随其他进程的内存分配变化，也不把交换文件计入圆环分母。
func physicalMiB() float64 {
	var state struct {
		Length, Load                                                                     uint32
		TotalPhys, AvailPhys, TotalPage, AvailPage, TotalVirtual, AvailVirtual, Extended uint64
	}
	state.Length = uint32(unsafe.Sizeof(state))
	if memoryStatus.Find() != nil {
		return 0
	}
	ok, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&state)))
	if ok == 0 {
		return 0
	}
	return float64(state.TotalPhys) / (1 << 20)
}

func (c *Collector) Close() {
	if c.query != 0 {
		queryClose.Call(c.query)
	}
	*c = Collector{}
}

func process(h windows.Handle) (uint64, uint64, bool) {
	var start, end, k, u windows.Filetime
	if windows.GetProcessTimes(h, &start, &end, &k, &u) != nil {
		return 0, 0, false
	}
	var mem memory
	mem.Size = uint32(unsafe.Sizeof(mem))
	if memInfo.Find() != nil {
		return 0, 0, false
	}
	result, _, _ := memInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&mem)), uintptr(mem.Size))
	ticks := (uint64(k.HighDateTime)<<32 | uint64(k.LowDateTime)) + (uint64(u.HighDateTime)<<32 | uint64(u.LowDateTime))
	return ticks, uint64(mem.Working), result != 0
}
func (c *Collector) Sample(pid uint32) Usage {
	now := time.Now()
	if pid != c.pid {
		c.Close()
		c.pid = pid
	}
	ticks, memoryBytes, ok := process(windows.CurrentProcess())
	if pid != 0 && pid != uint32(os.Getpid()) {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
		if err == nil {
			t, b, valid := process(h)
			windows.CloseHandle(h)
			ticks += t
			memoryBytes += b
			ok = ok && valid
		} else {
			ok = false
		}
	}
	if c.totalMiB == 0 {
		c.totalMiB = physicalMiB()
	}
	m := Usage{MiB: float64(memoryBytes) / (1 << 20), TotalMiB: c.totalMiB, MemoryOK: ok}
	if ok && !c.at.IsZero() && ticks >= c.last && now.After(c.at) {
		fraction := float64(ticks-c.last) / 1e7 / now.Sub(c.at).Seconds() / float64(runtime.NumCPU())
		m.CPU = min(100, max(0, 100*fraction))
		m.CPUOK = true
	}
	if ok {
		c.last = ticks
		c.at = now
	} else {
		c.at = time.Time{}
	}
	if pid != 0 {
		m.GPU, m.GPUOK = c.decode(pid)
	}
	return m
}

// 用播放器 PID 匹配 Windows GPU 引擎计数器。只展示 VideoDecode，CPU 解码不虚构 GPU 读数。
func (c *Collector) decode(pid uint32) (float64, bool) {
	if !c.init {
		c.init = true
		if queryOpen.Find() != nil || addCounter.Find() != nil || collect.Find() != nil || formatted.Find() != nil || queryClose.Find() != nil {
			return 0, false
		}
		err, _, _ := queryOpen.Call(0, 0, uintptr(unsafe.Pointer(&c.query)))
		if err != 0 {
			return 0, false
		}
		path := windows.StringToUTF16Ptr(`\GPU Engine(*)\Utilization Percentage`)
		err, _, _ = addCounter.Call(c.query, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&c.counter)))
		runtime.KeepAlive(path)
		if err != 0 {
			c.counter = 0
			return 0, false
		}
	}
	if c.counter == 0 {
		return 0, false
	}
	err, _, _ := collect.Call(c.query)
	if err != 0 {
		return 0, false
	}
	const double = 0x00000200
	var size, count uint32
	formatted.Call(c.counter, double, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if size == 0 || size > 8*1024*1024 {
		return 0, false
	}
	if len(c.storage)*8 < int(size) {
		c.storage = make([]uint64, (int(size)+7)/8+64)
	}
	size = uint32(len(c.storage) * 8)
	err, _, _ = formatted.Call(c.counter, double, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&c.storage[0])))
	if err != 0 || uintptr(count)*unsafe.Sizeof(item{}) > uintptr(len(c.storage)*8) {
		return 0, false
	}
	filter := fmt.Sprintf("pid_%d_", pid)
	var peak float64
	valid := false
	for _, it := range unsafe.Slice((*item)(unsafe.Pointer(&c.storage[0])), int(count)) {
		if it.Name == nil || it.Status > 1 {
			continue
		}
		key := windows.UTF16PtrToString(it.Name)
		if !strings.HasPrefix(key, filter) || !strings.Contains(key, "engtype_VideoDecode") {
			continue
		}
		if math.IsNaN(it.Value) || math.IsInf(it.Value, 0) {
			continue
		}
		valid = true
		peak = max(peak, it.Value)
	}
	runtime.KeepAlive(c.storage)
	return min(100, peak), valid
}
