package hid

import (
	"log"
	"sync"
	"time"

	"github.com/sstallion/go-hid"
)

const requestRetries = 5

const (
	readReportID = 0x06
	// readReportSize is the full feature report length. Windows rejects
	// shorter buffers, so reads always use at least this size.
	readReportSize = 1032
	nuphyVendorID  = 0x05AC
	nuphyProductID = 0x024F
	nuphyUsagePage = 0xFF00
	nuphyUsage     = 0x01
)

// Device represents NuPhy device handle.
type Device struct {
	Info *DeviceInfo

	// Windows splits the vendor interface into one collection per report ID,
	// macOS and Linux expose a single one. route caches the owner of each ID.
	handles []*hid.Device
	route   map[byte]*hid.Device
	debug   bool
	lock    *sync.Mutex
}

// Send the request and re-sends it if the request fails.
func (d *Device) Send(payload []byte) error {
	var err error
	for i := 0; i < requestRetries; i++ {
		if d.debug {
			log.Println("Send attempt", i+1)
		}
		err = d.send(payload)
		if err == nil {
			return nil
		}
	}
	if err != nil {
		return err
	}
	return ErrNotFound
}

// Send packet to the device.
func (d *Device) send(payload []byte) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	if d.debug {
		log.Printf("Send %v bytes: %v", len(payload), payload)
	}

	transferred, err := d.report(payload[0], func(h *hid.Device) (int, error) {
		return h.SendFeatureReport(payload)
	})
	if err != nil {
		return err
	}
	expected := len(payload)
	if transferred != len(payload) {
		return NewErrCountMismatch(expected, transferred)
	}

	d.waitSync()
	return nil
}

// Read packet from the device.
func (d *Device) Read(count int) ([]byte, error) {
	d.lock.Lock()
	defer d.lock.Unlock()
	size := count
	if size < readReportSize {
		size = readReportSize
	}
	buf := make([]byte, size)
	buf[0] = readReportID
	length, err := d.report(readReportID, func(h *hid.Device) (int, error) {
		return h.GetFeatureReport(buf)
	})
	if err != nil {
		return nil, err
	}
	packet := buf[1:count]
	if d.debug {
		if length > 0 {
			log.Printf("Read %v", buf)
		} else {
			log.Println("Read 0")
		}
	}
	d.waitSync()
	return packet, nil
}

// Request sends a request to the device.
func (d *Device) Request(payload []byte, count int) ([]byte, error) {
	var resp []byte
	var err error
	for i := 0; i < requestRetries; i++ {
		if d.debug {
			log.Println("Read attempt", i+1)
		}
		resp, err = d.tryRequest(payload, count)
		if len(resp) > 0 && resp[0] != 0 {
			return resp, nil
		}
	}
	if err != nil {
		return resp, err
	}
	return resp, ErrNotFound
}

// Close device handle.
// The function should be called after the end of operation with the device.
func (d *Device) Close() error {
	var err error
	for _, h := range d.handles {
		if e := h.Close(); e != nil {
			err = e
		}
	}
	return err
}

// report runs fn on the collection that owns reportID, finding it on first use.
func (d *Device) report(reportID byte, fn func(*hid.Device) (int, error)) (int, error) {
	if h, ok := d.route[reportID]; ok {
		return fn(h)
	}
	n, err := -1, ErrNotFound
	for _, h := range d.handles {
		n, err = fn(h)
		if err == nil {
			d.route[reportID] = h
			return n, nil
		}
	}
	return n, err
}

// Debug returns instance of device with enabled verbose logging
func (d *Device) Debug() *Device {
	dev := *d
	dev.debug = true
	return &dev
}

// GetInfo returns HID device information
func (d *Device) GetInfo() *DeviceInfo {
	return d.Info
}

func (d *Device) tryRequest(payload []byte, count int) ([]byte, error) {
	err := d.Send(payload)
	if err != nil {
		return nil, err
	}
	return d.Read(count)
}

func (d *Device) waitSync() {
	time.Sleep(time.Millisecond * 50)
}

// Open connection with the device
func Open() (*Device, error) {
	var paths []string
	err := hid.Enumerate(nuphyVendorID, nuphyProductID, func(info *hid.DeviceInfo) error {
		if info.Usage == nuphyUsage && info.UsagePage == nuphyUsagePage {
			paths = append(paths, info.Path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, ErrNotFound
	}
	d := &Device{
		route: make(map[byte]*hid.Device),
		lock:  new(sync.Mutex),
	}
	for _, path := range paths {
		handle, err := hid.OpenPath(path)
		if err != nil {
			_ = d.Close()
			return nil, err
		}
		d.handles = append(d.handles, handle)
	}
	d.Info, err = GetDeviceInfo(d.handles[0])
	if err != nil {
		_ = d.Close()
		return nil, err
	}
	return d, nil
}
