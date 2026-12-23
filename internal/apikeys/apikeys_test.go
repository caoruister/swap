package apikeys

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseKeys(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:30, another-key-456, third-key-789::5")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("keys = %+v", keys)
	}
	if keys[0].Label != "partner" || keys[0].RateLimitRPM != 30 {
		t.Fatalf("first key = %+v", keys[0])
	}
	if keys[1].Label != "key-2" || keys[1].RateLimitRPM != 0 {
		t.Fatalf("second key = %+v", keys[1])
	}
	if keys[2].Label != "key-3" || keys[2].RateLimitRPM != 5 {
		t.Fatalf("third key = %+v", keys[2])
	}

	for _, raw := range []string{
		"short:label",
		"valid-key-123:label:abc",
		"valid-key-123:label:0",
		"valid-key-123:dup,another-key-456:dup",
		"valid-key-123:label,valid-key-123:other",
	} {
		if _, err := ParseKeys(raw); err == nil {
			t.Fatalf("ParseKeys(%q) expected error", raw)
		}
	}
}

func TestRegistryAuthenticateAndUsage(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:2,anonymous-key-456:backup")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	r := New(keys, 10, time.Minute)
	key, ok := r.Authenticate("partner-key-123")
	if !ok || key.Label != "partner" {
		t.Fatalf("authenticate = %+v %v", key, ok)
	}
	if _, ok := r.Authenticate("wrong-key"); ok {
		t.Fatal("wrong key authenticated")
	}
	if r.Keys() != 2 {
		t.Fatalf("Keys = %d", r.Keys())
	}

	r.Record("partner", "/v1/quotes", 200)
	r.Record("partner", "/v1/swap/build", 400)
	r.Record("partner", "/v1/chains", 200)
	usage, ok := r.UsageForKey("partner")
	if !ok {
		t.Fatal("missing partner usage")
	}
	if usage.Requests != 3 || usage.Errors != 1 || usage.Quotes != 1 || usage.Builds != 1 || usage.RateLimitRPM != 2 {
		t.Fatalf("usage = %+v", usage)
	}
	if usage.LastUsedAt == nil {
		t.Fatal("LastUsedAt not set")
	}
	all := r.Usage()
	if len(all) != 2 || all[0].Label != "backup" || all[1].Label != "partner" {
		t.Fatalf("usage order = %+v", all)
	}

	metrics := r.PrometheusMetrics()
	for _, want := range []string{
		`swap_api_key_requests_total{label="partner",outcome="ok"} 2`,
		`swap_api_key_requests_total{label="partner",outcome="error"} 1`,
		`swap_api_key_quotes_total{label="partner"} 1`,
		`swap_api_key_builds_total{label="partner"} 1`,
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("metrics missing %q\n%s", want, metrics)
		}
	}
}

func TestRegistryPerKeyRateLimit(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:2,backup-key-456:backup:5")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	r := New(keys, 100, time.Minute)
	partner, _ := r.Authenticate("partner-key-123")
	backup, _ := r.Authenticate("backup-key-456")
	for i := 0; i < 2; i++ {
		if allowed, _, _ := r.Allow(partner); !allowed {
			t.Fatalf("partner request %d denied", i+1)
		}
	}
	if allowed, remaining, retry := r.Allow(partner); allowed || remaining != 0 || retry <= 0 {
		t.Fatalf("partner third request allowed=%v remaining=%d retry=%v", allowed, remaining, retry)
	}
	if allowed, _, _ := r.Allow(backup); !allowed {
		t.Fatal("backup key should have its own quota")
	}
}

func TestRegistryPersistsUsageAndMonthlyBreakdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "usage.json")
	keys, _ := ParseKeys("partner-key-123:partner:2,backup-key-456:backup")
	r, err := NewWithPath(keys, 10, time.Minute, path)
	if err != nil {
		t.Fatalf("NewWithPath: %v", err)
	}
	if !r.Persistent() {
		t.Fatal("expected persistent registry")
	}
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	r.now = func() time.Time { return now }
	if err := r.Record("partner", "/v1/quotes", 200); err != nil {
		t.Fatalf("Record: %v", err)
	}
	now = time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	if err := r.Record("partner", "/v1/swap/build", 500); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("usage file not created: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("usage file mode = %o want 600", info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read usage file: %v", err)
	}
	if strings.Contains(string(raw), "partner-key-123") {
		t.Fatal("usage file must not contain secret key values")
	}

	reloaded, err := NewWithPath(keys, 10, time.Minute, path)
	if err != nil {
		t.Fatalf("reload NewWithPath: %v", err)
	}
	usage, ok := reloaded.UsageForKey("partner")
	if !ok {
		t.Fatal("missing partner usage")
	}
	if usage.Requests != 2 || usage.Errors != 1 || usage.Quotes != 1 || usage.Builds != 1 {
		t.Fatalf("reloaded usage = %+v", usage)
	}
	if usage.Months["2026-12"].Quotes != 1 || usage.Months["2027-01"].Builds != 1 || usage.Months["2027-01"].Errors != 1 {
		t.Fatalf("monthly totals = %+v", usage.Months)
	}
	december, ok := reloaded.UsageForKeyMonth("partner", "2026-12")
	if !ok || december.Requests != 1 || december.Quotes != 1 || december.Builds != 0 {
		t.Fatalf("december usage = %+v ok=%v", december, ok)
	}
	january, ok := reloaded.UsageForKeyMonth("partner", "2027-01")
	if !ok || january.Requests != 1 || january.Errors != 1 || january.Builds != 1 {
		t.Fatalf("january usage = %+v ok=%v", january, ok)
	}

	// Historical usage for a removed key remains visible to admin queries.
	onlyBackup, _ := ParseKeys("backup-key-456:backup")
	reloaded, err = NewWithPath(onlyBackup, 10, time.Minute, path)
	if err != nil {
		t.Fatalf("reload with removed key: %v", err)
	}
	all := reloaded.Usage()
	if len(all) != 2 || all[0].Label != "backup" || all[1].Label != "partner" {
		t.Fatalf("historical usage labels = %+v", all)
	}
}

func TestNewWithPathDecodeError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := NewWithPath(nil, 10, time.Minute, path); err == nil || !strings.Contains(err.Error(), "decode usage store") {
		t.Fatalf("error = %v", err)
	}
}

func TestManagedKeysLifecycleAndPersistence(t *testing.T) {
	dir := t.TempDir()
	usagePath := filepath.Join(dir, "usage.json")
	keysPath := filepath.Join(dir, "api-keys.json")
	r, err := NewWithOptions(nil, 20, time.Minute, usagePath, keysPath)
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if !r.CanManageKeys() || !r.Persistent() {
		t.Fatalf("flags managed=%v persistent=%v", r.CanManageKeys(), r.Persistent())
	}
	secret, info, err := r.CreateKey("partner", 30)
	if err != nil {
		t.Fatalf("CreateKey: %v", err)
	}
	if !strings.HasPrefix(secret, "swp_") || len(secret) != 68 {
		t.Fatalf("secret = %q", secret)
	}
	if info.Label != "partner" || info.Source != "managed" || info.RateLimitRPM != 30 || len(info.Fingerprint) != 16 || info.CreatedAt == nil {
		t.Fatalf("info = %+v", info)
	}
	key, ok := r.Authenticate(secret)
	if !ok || key.Label != "partner" || key.RateLimitRPM != 30 {
		t.Fatalf("authenticate = %+v ok=%v", key, ok)
	}
	if _, _, err := r.CreateKey("partner", 10); err == nil || !errors.Is(err, ErrDuplicateLabel) {
		t.Fatalf("duplicate label error = %v", err)
	}
	if _, _, err := r.CreateKey("bad label", 10); err == nil || !errors.Is(err, ErrInvalidLabel) {
		t.Fatalf("invalid label error = %v", err)
	}
	if _, _, err := r.CreateKey("bad-rpm", -1); err == nil || !errors.Is(err, ErrInvalidRateLimit) {
		t.Fatalf("invalid rpm error = %v", err)
	}
	autoSecret, autoInfo, err := r.CreateKey("", 0)
	if err != nil || autoInfo.Label != "key-1" || autoInfo.RateLimitRPM != 20 || autoSecret == "" {
		t.Fatalf("auto key = %+v secret=%q err=%v", autoInfo, autoSecret, err)
	}

	raw, err := os.ReadFile(keysPath)
	if err != nil {
		t.Fatalf("read keys file: %v", err)
	}
	if strings.Contains(string(raw), secret) || strings.Contains(string(raw), autoSecret) {
		t.Fatal("API key file must not contain plaintext secrets")
	}
	if info, err := os.Stat(keysPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("keys file stat=%v err=%v", info, err)
	}

	reloaded, err := NewWithOptions(nil, 20, time.Minute, usagePath, keysPath)
	if err != nil {
		t.Fatalf("reload NewWithOptions: %v", err)
	}
	if key, ok := reloaded.Authenticate(secret); !ok || key.Label != "partner" {
		t.Fatalf("reloaded authenticate = %+v ok=%v", key, ok)
	}
	infos := reloaded.KeyInfos()
	if len(infos) != 2 || infos[0].Label != "key-1" || infos[1].Label != "partner" || infos[1].Source != "managed" {
		t.Fatalf("KeyInfos = %+v", infos)
	}
	if err := reloaded.Record("partner", "/v1/quotes", 200); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := reloaded.DeleteKey("partner"); err != nil {
		t.Fatalf("DeleteKey: %v", err)
	}
	if _, ok := reloaded.Authenticate(secret); ok {
		t.Fatal("deleted key still authenticates")
	}
	if usage, ok := reloaded.UsageForKey("partner"); !ok || usage.Quotes != 1 {
		t.Fatalf("historical usage after delete = %+v ok=%v", usage, ok)
	}
	if err := reloaded.DeleteKey("missing"); err == nil || !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("delete missing error = %v", err)
	}
	reloadedAgain, err := NewWithOptions(nil, 20, time.Minute, usagePath, keysPath)
	if err != nil {
		t.Fatalf("reload again: %v", err)
	}
	if _, ok := reloadedAgain.Authenticate(secret); ok {
		t.Fatal("deleted key restored after reload")
	}
}

func TestDeleteEnvironmentKeyRejected(t *testing.T) {
	keys, _ := ParseKeys("env-key-12345:envkey")
	r, err := NewWithOptions(keys, 10, time.Minute, "", filepath.Join(t.TempDir(), "api-keys.json"))
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if err := r.DeleteKey("envkey"); !errors.Is(err, ErrEnvironmentKey) {
		t.Fatalf("delete env key error = %v", err)
	}
	memory := New(keys, 10, time.Minute)
	if _, _, err := memory.CreateKey("new", 10); !errors.Is(err, ErrManagedKeysOff) {
		t.Fatalf("create without keys file error = %v", err)
	}
}
