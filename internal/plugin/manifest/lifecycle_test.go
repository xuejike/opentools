package manifest

import (
	"testing"
)

func TestValidateLifecycle(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name: "valid lifecycle hooks",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}],
				"lifecycle": {
					"hooks": ["init", "ready", "activate", "deactivate", "suspend", "resume", "destroy"]
				}
			}`,
			wantErr: false,
		},
		{
			name: "empty lifecycle",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}],
				"lifecycle": {
					"hooks": []
				}
			}`,
			wantErr: false,
		},
		{
			name: "no lifecycle",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}]
			}`,
			wantErr: false,
		},
		{
			name: "invalid hook name",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}],
				"lifecycle": {
					"hooks": ["invalid_hook"]
				}
			}`,
			wantErr: true,
		},
		{
			name: "duplicate hook",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}],
				"lifecycle": {
					"hooks": ["init", "init"]
				}
			}`,
			wantErr: true,
		},
		{
			name: "empty hook string",
			input: `{
				"id": "com.example.test",
				"name": "Test",
				"version": "1.0.0",
				"apiVersion": 1,
				"main": "plugin.wasm",
				"features": [{"code": "test", "explain": "Test", "cmds": [{"type": "keyword", "label": "test", "match": "test"}]}],
				"lifecycle": {
					"hooks": [""]
				}
			}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, verrs := ParseWithCustomData([]byte(tt.input))
			if m == nil && len(verrs) > 0 {
				if !tt.wantErr {
					t.Errorf("ParseWithCustomData() failed: %v", verrs[0])
				}
				return
			}

			errs := Validate(m)
			hasErr := len(errs) > 0
			if hasErr != tt.wantErr {
				t.Errorf("Validate() hasErr = %v, want %v, errs = %v", hasErr, tt.wantErr, errs)
			}
		})
	}
}

func TestHasLifecycleHook(t *testing.T) {
	tests := []struct {
		name   string
		m      *Manifest
		hook   string
		expect bool
	}{
		{
			name: "hook exists",
			m: &Manifest{
				Lifecycle: &Lifecycle{
					Hooks: []string{"init", "ready", "destroy"},
				},
			},
			hook:   "init",
			expect: true,
		},
		{
			name: "hook not exists",
			m: &Manifest{
				Lifecycle: &Lifecycle{
					Hooks: []string{"init", "ready"},
				},
			},
			hook:   "destroy",
			expect: false,
		},
		{
			name:   "no lifecycle",
			m:      &Manifest{},
			hook:   "init",
			expect: false,
		},
		{
			name: "empty hooks",
			m: &Manifest{
				Lifecycle: &Lifecycle{
					Hooks: []string{},
				},
			},
			hook:   "init",
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasLifecycleHook(tt.m, tt.hook)
			if got != tt.expect {
				t.Errorf("HasLifecycleHook() = %v, want %v", got, tt.expect)
			}
		})
	}
}

func TestValidLifecycleHooks(t *testing.T) {
	expectedHooks := []string{
		LifecycleInit,
		LifecycleReady,
		LifecycleActivate,
		LifecycleDeactivate,
		LifecycleSuspend,
		LifecycleResume,
		LifecycleDestroy,
	}

	for _, hook := range expectedHooks {
		if !ValidLifecycleHooks[hook] {
			t.Errorf("ValidLifecycleHooks[%q] = false, want true", hook)
		}
	}

	// 测试无效 hook
	if ValidLifecycleHooks["invalid"] {
		t.Error("ValidLifecycleHooks[\"invalid\"] = true, want false")
	}
}
