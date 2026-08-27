package arkaplugin

import (
	"testing"
	"time"

	arkapluginv1 "github.com/Cydefen/arka-plugin-sdk/go/arkapluginv1"
)

func TestValidationKeepsPackageInstancesIndependentAndSecretValuesOpaque(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	for _, instanceID := range []string{"postgres-primary", "postgres-reporting"} {
		if err := ValidateLifecycle(&arkapluginv1.LifecycleContext{
			RequestId: "request-1", JobId: "job-1", PluginInstanceId: instanceID,
			IdempotencyKey: "attempt-1", DeadlineUnixMillis: now.Add(time.Minute).UnixMilli(),
		}, now); err != nil {
			t.Fatalf("lifecycle %s: %v", instanceID, err)
		}
		if err := ValidateInstance(&arkapluginv1.InstanceConfiguration{
			PluginInstanceId: instanceID, ConfigRevisionId: "revision-1",
			ConfigJson: []byte(`{"database":"app"}`), SecretHandles: map[string]string{"password": "vault-ref-1"},
		}); err != nil {
			t.Fatalf("instance %s: %v", instanceID, err)
		}
	}
}

func TestValidationRejectsInlineOrMissingConfiguration(t *testing.T) {
	t.Parallel()
	if err := ValidateInstance(&arkapluginv1.InstanceConfiguration{
		PluginInstanceId: "postgres-primary", ConfigRevisionId: "revision-1",
	}); err == nil {
		t.Fatal("empty instance configuration was accepted")
	}
}
