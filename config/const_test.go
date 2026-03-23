package config

import "testing"

func TestAppName(t *testing.T) {
	if AppName != "SafeEngine" {
		t.Errorf("expected AppName to be 'SafeEngine', got '%s'", AppName)
	}
}
