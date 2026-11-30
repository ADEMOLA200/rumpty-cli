package api

import "context"

// Plan is a VM size and its price.
type Plan struct {
	UID               string `json:"uid"`
	Name              string `json:"name"`
	Slug              string `json:"slug"`
	Kind              string `json:"kind"`
	ZoneSlug          string `json:"zone_slug,omitempty"`
	VCPU              int    `json:"vcpu"`
	MemoryMiB         int    `json:"memory_mib"`
	DiskGiB           int    `json:"included_disk_gib"`
	EgressGiB         int    `json:"included_egress_gib"`
	MonthlyPriceCents int64  `json:"monthly_price_cents"`
	HourlyPriceMicros int64  `json:"hourly_price_micros"`
	Currency          string `json:"currency"`
	DefaultRuntimeMin int    `json:"default_runtime_mins,omitempty"`
	Available         bool   `json:"available"`
}

// Image is an OS image a VM can boot from.
type Image struct {
	UID          string `json:"uid"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Family       string `json:"family,omitempty"`
	Version      string `json:"version,omitempty"`
	Architecture string `json:"architecture,omitempty"`
	Desktop      bool   `json:"desktop"`
	Enabled      bool   `json:"enabled"`
}

// Zone is a location VMs can be created in.
type Zone struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	Default     bool   `json:"default"`
}

func (c *Client) ListPlans(ctx context.Context) ([]Plan, error) {
	var data []Plan
	if err := c.get(ctx, "/v1/plans", &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []Plan{}, nil
	}
	return data, nil
}

func (c *Client) ListImages(ctx context.Context) ([]Image, error) {
	var data []Image
	if err := c.get(ctx, "/v1/images", &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []Image{}, nil
	}
	return data, nil
}

func (c *Client) ListZones(ctx context.Context) ([]Zone, error) {
	var data []Zone
	if err := c.get(ctx, "/v1/zones", &data); err != nil {
		return nil, err
	}
	if data == nil {
		return []Zone{}, nil
	}
	return data, nil
}
