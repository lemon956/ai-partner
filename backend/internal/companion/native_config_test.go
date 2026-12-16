package companion

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestNativeProtocolExamplePersistsOperationsAndAuthReferences(t *testing.T) {
	raw, err := os.ReadFile("../../../config/native-protocols.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err := yaml.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	fragmentJSON, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var fragment FileDocument
	if err := json.Unmarshal(fragmentJSON, &fragment); err != nil {
		t.Fatal(err)
	}
	// Merge the documented fragment; loading it as a replacement would remove
	// the existing chat model while retaining the old binding to that model.
	initial := DefaultSettings()
	initial.Endpoints = append(initial.Endpoints, fragment.Settings.Endpoints...)
	initial.Profiles = append(initial.Profiles, fragment.Settings.Profiles...)
	merged, err := encodeDocument(DefaultDocument(initial))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(merged, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	store := testStore(t)
	if err := store.BootstrapCatalog(context.Background(), doc.Settings); err != nil {
		t.Fatal(err)
	}
	catalog, err := store.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	settings := catalog.apply(DefaultSettings())
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Models) != len(doc.Settings.Profiles) {
		t.Fatal("native example lost entries")
	}
	var native int
	for _, p := range settings.Profiles {
		for _, op := range p.Operations {
			if op.Protocol == "bedrock.converse" || op.Protocol == "dashscope.asr.task" || op.Protocol == "dashscope.tts.task" || op.Protocol == "openai.realtime.transcription" {
				native++
			}
		}
	}
	if native != 7 {
		t.Fatal("native operation count", native)
	}
	for _, expected := range doc.Settings.Endpoints {
		var actual *ModelEndpoint
		for i := range catalog.Endpoints {
			if catalog.Endpoints[i].ID == expected.ID {
				actual = &catalog.Endpoints[i]
				break
			}
		}
		if actual == nil {
			t.Fatal("database lost native endpoint", expected.ID)
		}
		before, _ := json.Marshal(expected.Auth)
		after, _ := json.Marshal(actual.Auth)
		if string(before) != string(after) {
			t.Fatal("database changed authentication references", expected.ID)
		}
	}
}

func TestLiveToolsCallbackExampleRoundtrip(t *testing.T) {
	raw, e := os.ReadFile("../../../config/live-tools-callbacks.example.yaml")
	if e != nil {
		t.Fatal(e)
	}
	var yamlValue any
	if e = yaml.Unmarshal(raw, &yamlValue); e != nil {
		t.Fatal(e)
	}
	raw, e = json.Marshal(yamlValue)
	if e != nil {
		t.Fatal(e)
	}
	var fragment FileDocument
	if e = json.Unmarshal(raw, &fragment); e != nil {
		t.Fatal(e)
	}
	settings := DefaultSettings()
	settings.Endpoints = append(settings.Endpoints, fragment.Settings.Endpoints...)
	settings.Profiles = append(settings.Profiles, fragment.Settings.Profiles...)
	settings.ProtocolCompatibilities = fragment.Settings.ProtocolCompatibilities
	if e = settings.Validate(); e != nil {
		t.Fatal("documented configuration invalid", e)
	}
	store := testStore(t)
	if e = store.BootstrapCatalog(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	catalog, e := store.Catalog(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	restored := catalog.apply(DefaultSettings())
	if e = restored.Validate(); e != nil {
		t.Fatal(e)
	}
	if len(catalog.ProtocolCompatibilities) != 1 || catalog.ProtocolCompatibilities[0].Task.Callback.SecretRef != "PARTNER_MODEL_CALLBACK_KEY" {
		t.Fatal("callback config lost")
	}
	for _, v := range restored.Profiles {
		if v.ID == "native-tools" && !v.Operations["tools"].Parameters.Generation.NativeTools {
			t.Fatal("native tool switch lost")
		}
	}
}
