package companion

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGRPCExamplePersistsDescriptorMappingsAndMethods(t *testing.T) {
	raw, err := os.ReadFile("../../../config/grpc.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err := yaml.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var fragment FileDocument
	if err := json.Unmarshal(encoded, &fragment); err != nil {
		t.Fatal(err)
	}
	s := DefaultSettings()
	s.ProtocolCompatibilities = fragment.Settings.ProtocolCompatibilities
	s.Endpoints = fragment.Settings.Endpoints
	s.Profiles = append(s.Profiles, fragment.Settings.Profiles...)
	encoded, err = encodeDocument(DefaultDocument(s))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(encoded, DefaultSettings())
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
	if len(catalog.ProtocolCompatibilities) != 3 || len(catalog.Models) != 4 {
		t.Fatal("gRPC descriptors or models lost")
	}
	count := 0
	for _, p := range settings.Profiles {
		for id, op := range p.Operations {
			if op.Protocol == "openai.chat_completions" {
				continue
			}
			p.selectedOperation = id
			resolved, err := p.forOperation(op.Capability)
			if err != nil {
				t.Fatal(err)
			}
			method, path, err := grpcMethod(resolved)
			if err != nil {
				t.Fatal(err)
			}
			if id == "stream" && string(method.Name()) != "ChatStream" {
				t.Fatal("per-operation RPC path lost", path)
			}
			count++
		}
	}
	if count != 4 {
		t.Fatal("native RPC operations lost", count)
	}
	if settings.profileID("chat") != "default" {
		t.Fatal("example changed existing chat assignment")
	}
}
