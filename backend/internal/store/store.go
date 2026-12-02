package store

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Device 是设备主数据的最小表示（P0-A）。
type Device struct {
	ID        string     `json:"id"`
	OrgID     string     `json:"orgId"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Status    string     `json:"status"`
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
}

// Store 是内存实现，用于 P0-A 打通链路；P0-A 后半段替换为 MySQL 实现。
type Store struct {
	mu      sync.RWMutex
	devices map[string]Device
}

func New() *Store { return &Store{devices: make(map[string]Device)} }

// Create 写入设备，code 冲突返回错误。
func (s *Store) Create(d Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d.ID == "" {
		return errors.New("device id required")
	}
	for _, v := range s.devices {
		if v.Code == d.Code && v.DeletedAt == nil {
			return fmt.Errorf("device code %q already exists", d.Code)
		}
	}
	s.devices[d.ID] = d
	return nil
}

// List 返回未软删的设备。
func (s *Store) List() []Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Device, 0, len(s.devices))
	for _, d := range s.devices {
		if d.DeletedAt == nil {
			out = append(out, d)
		}
	}
	return out
}
