package algokit

import (
	"encoding/json"
	"testing"
)

func TestParseArc56Contract(t *testing.T) {
	jsonData := `{
		"name": "TestContract",
		"desc": "A test contract",
		"arcs": [56],
		"methods": [
			{
				"name": "hello",
				"args": [{"type": "string", "name": "name"}],
				"returns": {"type": "string"},
				"actions": {"create": [], "call": ["NoOp"]},
				"readonly": false
			},
			{
				"name": "create",
				"args": [],
				"returns": {"type": "void"},
				"actions": {"create": ["NoOp"], "call": []},
				"readonly": false
			}
		],
		"structs": {
			"MyStruct": [
				{"name": "field_a", "type": "uint64"},
				{"name": "field_b", "type": "address"}
			]
		},
		"state": {
			"schema": {
				"global": {"ints": 1, "bytes": 2},
				"local": {"ints": 0, "bytes": 0}
			},
			"keys": {"global": {}, "local": {}, "box": {}},
			"maps": {"global": {}, "local": {}, "box": {}}
		},
		"bareActions": {"create": ["NoOp"], "call": []}
	}`

	contract, err := ParseArc56Contract([]byte(jsonData))
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if contract.Name != "TestContract" {
		t.Errorf("expected name TestContract, got %s", contract.Name)
	}

	if len(contract.Methods) != 2 {
		t.Errorf("expected 2 methods, got %d", len(contract.Methods))
	}

	if contract.Methods[0].Name != "hello" {
		t.Errorf("expected first method name hello, got %s", contract.Methods[0].Name)
	}

	if contract.Methods[0].Args[0].Type != "string" {
		t.Errorf("expected arg type string, got %s", contract.Methods[0].Args[0].Type)
	}

	if contract.Methods[0].Returns.Type != "string" {
		t.Errorf("expected return type string, got %s", contract.Methods[0].Returns.Type)
	}

	if len(contract.Structs) != 1 {
		t.Errorf("expected 1 struct, got %d", len(contract.Structs))
	}

	fields, ok := contract.Structs["MyStruct"]
	if !ok {
		t.Fatal("expected MyStruct in structs")
	}
	if len(fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(fields))
	}

	if contract.State.Schema.Global.Ints != 1 || contract.State.Schema.Global.Bytes != 2 {
		t.Errorf("unexpected global schema: %+v", contract.State.Schema.Global)
	}

	if len(contract.BareActions.Create) != 1 || contract.BareActions.Create[0] != "NoOp" {
		t.Errorf("unexpected bare actions create: %v", contract.BareActions.Create)
	}
}

func TestGetSignature(t *testing.T) {
	method := Arc56Method{
		Name: "hello",
		Args: []Arc56Arg{
			{Type: "string", Name: "name"},
		},
		Returns: Arc56Return{Type: "string"},
	}

	sig := method.GetSignature()
	if sig != "hello(string)string" {
		t.Errorf("expected hello(string)string, got %s", sig)
	}
}

func TestArc56ContractRoundTrip(t *testing.T) {
	original := &Arc56Contract{
		Name: "RoundTrip",
		Arcs: []int{56},
		Methods: []Arc56Method{
			{
				Name: "test",
				Args: []Arc56Arg{{Type: "uint64", Name: "val"}},
				Returns: Arc56Return{Type: "uint64"},
				Actions: MethodActions{Create: []string{}, Call: []string{"NoOp"}},
			},
		},
		Structs: map[string][]StructField{},
		State: Arc56State{
			Schema: StateSchema{
				Global: SchemaValues{Ints: 1, Bytes: 0},
				Local:  SchemaValues{Ints: 0, Bytes: 0},
			},
			Keys: StateKeys{
				Global: map[string]StateKeyDef{},
				Local:  map[string]StateKeyDef{},
				Box:    map[string]StateKeyDef{},
			},
			Maps: StateMaps{
				Global: map[string]StateMapDef{},
				Local:  map[string]StateMapDef{},
				Box:    map[string]StateMapDef{},
			},
		},
		BareActions: BareActions{Create: []string{"NoOp"}, Call: []string{}},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	parsed, err := ParseArc56Contract(data)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if parsed.Name != original.Name {
		t.Errorf("name mismatch: %s vs %s", parsed.Name, original.Name)
	}

	if len(parsed.Methods) != len(original.Methods) {
		t.Errorf("method count mismatch: %d vs %d", len(parsed.Methods), len(original.Methods))
	}
}
