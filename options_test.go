package options

import (
	"testing"
)

type Config struct {
	Name  string
	Port  int
	Debug bool
}

var (
	WithName  = Make(func(c *Config, v string) { c.Name = v })
	WithPort  = Make(func(c *Config, v int) { c.Port = v })
	WithDebug = Make(func(c *Config, v bool) { c.Debug = v })
)

func TestApply(t *testing.T) {
	cfg := Apply(
		WithName("test"),
		WithPort(8080),
		WithDebug(true),
	)

	if cfg.Name != "test" {
		t.Errorf("expected Name = test, got %s", cfg.Name)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected Port = 8080, got %d", cfg.Port)
	}
	if cfg.Debug != true {
		t.Errorf("expected Debug = true, got %v", cfg.Debug)
	}
}

func TestApplyTo(t *testing.T) {
	cfg := &Config{Name: "default"}
	ApplyTo(cfg, WithName("updated"))

	if cfg.Name != "updated" {
		t.Errorf("expected Name = updated, got %s", cfg.Name)
	}
}

func TestApplyWithDefault(t *testing.T) {
	defaults := Config{Name: "default", Port: 80, Debug: false}
	cfg := ApplyWithDefault(defaults, WithName("new"))

	if cfg.Name != "new" {
		t.Errorf("expected Name = new, got %s", cfg.Name)
	}
	if cfg.Port != 80 {
		t.Errorf("expected Port = 80, got %d", cfg.Port)
	}
	if cfg.Debug != false {
		t.Errorf("expected Debug = false, got %v", cfg.Debug)
	}
}

func TestCombine(t *testing.T) {
	combined := Combine(
		WithName("combo"),
		WithPort(443),
	)

	cfg := Apply(combined)

	if cfg.Name != "combo" {
		t.Errorf("expected Name = combo, got %s", cfg.Name)
	}
	if cfg.Port != 443 {
		t.Errorf("expected Port = 443, got %d", cfg.Port)
	}
}

func TestNilOption(t *testing.T) {
	cfg := &Config{Name: "default"}
	var nilOption Option[Config] = nil

	ApplyTo(cfg, nilOption)

	if cfg.Name != "default" {
		t.Errorf("nil options should not change value, got %s", cfg.Name)
	}
}
