package api

import (
	"encoding/json"
	"testing"

	"github.com/awa/go-iap/appstore"
)

func TestBundleTransitions(t *testing.T) {
	var renewal JWSRenewalInfoDecodedPayload
	if err := json.Unmarshal([]byte(`{"willUnbundle":true,"expirationIntent":6}`), &renewal); err != nil {
		t.Fatal(err)
	}
	if renewal.WillUnbundle == nil || !*renewal.WillUnbundle || renewal.ExpirationIntent != ExpirationIntentUnbundled {
		t.Errorf("unexpected renewal: %+v", renewal)
	}
	var tx JWSTransaction
	if err := json.Unmarshal([]byte(`{"revocationReason":2}`), &tx); err != nil {
		t.Fatal(err)
	}
	if tx.RevocationReason == nil || *tx.RevocationReason != RevocationReasonBundleUpgrade {
		t.Errorf("unexpected reason: %v", tx.RevocationReason)
	}
}

func TestSubscriptionBundlePayloads(t *testing.T) {
	const fields = `"bundleTransactionId":"001","bundleOriginalTransactionId":"002","bundleProductId":"suite","bundleSubscriptionGroupIdentifier":"003"`
	for _, payload := range []any{&JWSTransaction{}, &appstore.JWSTransactionDecodedPayload{}, &JWSRenewalInfoDecodedPayload{}, &appstore.JWSRenewalInfoDecodedPayload{}} {
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		var empty map[string]json.RawMessage
		if err := json.Unmarshal(data, &empty); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"willUnbundle", "bundleTransactionId", "bundleOriginalTransactionId", "bundleProductId", "bundleSubscriptionGroupIdentifier", "previousOriginalTransactionId"} {
			if _, ok := empty[key]; ok {
				t.Errorf("%T unexpectedly includes %s", payload, key)
			}
		}
		extra := `"previousOriginalTransactionId":"004","revocationReason":2`
		switch payload.(type) {
		case *JWSRenewalInfoDecodedPayload, *appstore.JWSRenewalInfoDecodedPayload:
			extra = `"willUnbundle":false,"expirationIntent":6`
		}
		input := []byte("{" + fields + "," + extra + "}")
		if err := json.Unmarshal(input, payload); err != nil {
			t.Fatal(err)
		}
		data, err = json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		var want, got map[string]json.RawMessage
		if err := json.Unmarshal(input, &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		for key, value := range want {
			if string(got[key]) != string(value) {
				t.Errorf("%T.%s = %s, want %s", payload, key, got[key], value)
			}
		}
	}
}
