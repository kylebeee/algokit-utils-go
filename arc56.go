package algokit

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/algorand/go-algorand-sdk/v2/abi"
)

// Arc56Contract represents an ARC-56 application specification.
type Arc56Contract struct {
	Name             string                       `json:"name"`
	Desc             string                       `json:"desc,omitempty"`
	Arcs             []int                        `json:"arcs"`
	Methods          []Arc56Method                `json:"methods"`
	Structs          map[string][]StructField     `json:"structs"`
	State            Arc56State                   `json:"state"`
	BareActions      BareActions                  `json:"bareActions"`
	Source           *AppSource                   `json:"source,omitempty"`
	ByteCode         *AppByteCode                 `json:"byteCode,omitempty"`
	Networks         map[string]NetworkInfo       `json:"networks,omitempty"`
	SourceInfo       *SourceInfo                  `json:"sourceInfo,omitempty"`
	CompilerInfo     *CompilerInfo                `json:"compilerInfo,omitempty"`
	Events           []Arc56Event                 `json:"events,omitempty"`
	TemplateVars     map[string]TemplateVar       `json:"templateVariables,omitempty"`
}

// Arc56Method represents a method in an ARC-56 application specification.
type Arc56Method struct {
	Name            string          `json:"name"`
	Desc            string          `json:"desc,omitempty"`
	Args            []Arc56Arg      `json:"args"`
	Returns         Arc56Return     `json:"returns"`
	Actions         MethodActions   `json:"actions"`
	Readonly        bool            `json:"readonly"`
	Events          []Arc56Event    `json:"events,omitempty"`
	Recommendations json.RawMessage `json:"recommendations,omitempty"`
}

// GetSignature returns the ABI method signature string (e.g. "hello(string)string").
func (m *Arc56Method) GetSignature() string {
	args := make([]string, len(m.Args))
	for i, arg := range m.Args {
		args[i] = arg.Type
	}
	return fmt.Sprintf("%s(%s)%s", m.Name, strings.Join(args, ","), m.Returns.Type)
}

// ToABIMethod converts an Arc56Method to the SDK's abi.Method.
func (m *Arc56Method) ToABIMethod() (abi.Method, error) {
	return abi.MethodFromSignature(m.GetSignature())
}

// Arc56Arg represents a method argument in an ARC-56 spec.
type Arc56Arg struct {
	Type        string `json:"type"`
	Name        string `json:"name,omitempty"`
	Desc        string `json:"desc,omitempty"`
	Struct      string `json:"struct,omitempty"`
	DefaultValue json.RawMessage `json:"defaultValue,omitempty"`
}

// Arc56Return represents a method return type in an ARC-56 spec.
type Arc56Return struct {
	Type   string `json:"type"`
	Desc   string `json:"desc,omitempty"`
	Struct string `json:"struct,omitempty"`
}

// MethodActions defines which OnCompletion actions are allowed.
type MethodActions struct {
	Create []string `json:"create"`
	Call   []string `json:"call"`
}

// Arc56State represents the state schema of an application.
type Arc56State struct {
	Schema StateSchema     `json:"schema"`
	Keys   StateKeys       `json:"keys"`
	Maps   StateMaps       `json:"maps"`
}

// StateSchema defines the number of ints and bytes in state.
type StateSchema struct {
	Global SchemaValues `json:"global"`
	Local  SchemaValues `json:"local"`
}

// SchemaValues defines the number of ints and bytes.
type SchemaValues struct {
	Ints  uint64 `json:"ints"`
	Bytes uint64 `json:"bytes"`
}

// StateKeys defines the state keys for global, local, and box storage.
type StateKeys struct {
	Global map[string]StateKeyDef `json:"global"`
	Local  map[string]StateKeyDef `json:"local"`
	Box    map[string]StateKeyDef `json:"box"`
}

// StateKeyDef defines a single state key.
type StateKeyDef struct {
	KeyType   string `json:"keyType"`
	ValueType string `json:"valueType"`
	Key       string `json:"key"`
	Desc      string `json:"desc,omitempty"`
}

// StateMaps defines the state maps for global, local, and box storage.
type StateMaps struct {
	Global map[string]StateMapDef `json:"global"`
	Local  map[string]StateMapDef `json:"local"`
	Box    map[string]StateMapDef `json:"box"`
}

// StateMapDef defines a state map.
type StateMapDef struct {
	KeyType   string `json:"keyType"`
	ValueType string `json:"valueType"`
	Prefix    string `json:"prefix,omitempty"`
	Desc      string `json:"desc,omitempty"`
}

// BareActions defines which bare (no-method) OnCompletion actions are allowed.
type BareActions struct {
	Create []string `json:"create"`
	Call   []string `json:"call"`
}

// AppSource contains the base64-encoded TEAL source programs.
type AppSource struct {
	Approval string `json:"approval"`
	Clear    string `json:"clear"`
}

// AppByteCode contains the base64-encoded compiled program bytes.
type AppByteCode struct {
	Approval string `json:"approval"`
	Clear    string `json:"clear"`
}

// GetApprovalBytes decodes the approval program bytes.
func (b *AppByteCode) GetApprovalBytes() ([]byte, error) {
	return base64.StdEncoding.DecodeString(b.Approval)
}

// GetClearBytes decodes the clear program bytes.
func (b *AppByteCode) GetClearBytes() ([]byte, error) {
	return base64.StdEncoding.DecodeString(b.Clear)
}

// NetworkInfo contains network-specific information for a contract.
type NetworkInfo struct {
	AppID uint64 `json:"appID"`
}

// SourceInfo contains source mapping information for debugging.
type SourceInfo struct {
	Approval SourceInfoProgram `json:"approval"`
	Clear    SourceInfoProgram `json:"clear"`
}

// SourceInfoProgram contains source info for a single program.
type SourceInfoProgram struct {
	SourceInfo     []SourceInfoEntry `json:"sourceInfo"`
	PcOffsetMethod string            `json:"pcOffsetMethod"`
}

// SourceInfoEntry maps a program counter range to source info.
type SourceInfoEntry struct {
	PC          []uint64 `json:"pc"`
	ErrorMessage string  `json:"errorMessage,omitempty"`
}

// CompilerInfo contains information about the compiler used.
type CompilerInfo struct {
	Compiler        string          `json:"compiler"`
	CompilerVersion CompilerVersion `json:"compilerVersion"`
}

// CompilerVersion represents a semantic version.
type CompilerVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
	Patch int `json:"patch"`
}

// Arc56Event represents an event defined in an ARC-56 spec.
type Arc56Event struct {
	Name string     `json:"name"`
	Desc string     `json:"desc,omitempty"`
	Args []Arc56Arg `json:"args"`
}

// StructField represents a field in a struct definition.
type StructField struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// TemplateVar represents a template variable in an ARC-56 spec.
type TemplateVar struct {
	Type         string `json:"type"`
	DefaultValue string `json:"defaultValue,omitempty"`
}

// ParseArc56Contract parses an ARC-56 JSON specification.
func ParseArc56Contract(data []byte) (*Arc56Contract, error) {
	var contract Arc56Contract
	if err := json.Unmarshal(data, &contract); err != nil {
		return nil, fmt.Errorf("failed to parse ARC-56 contract: %w", err)
	}
	return &contract, nil
}

// Arc32AppSpec represents an ARC-32 application specification.
type Arc32AppSpec struct {
	Hints    map[string]Arc32Hint `json:"hints"`
	Source   Arc32Source           `json:"source"`
	Schema   Arc32Schema          `json:"schema"`
	Contract abi.Contract          `json:"contract"`
	State    *Arc32State          `json:"state,omitempty"`
	BareCallConfig map[string]string `json:"bare_call_config,omitempty"`
}

// Arc32Hint contains hints for a method.
type Arc32Hint struct {
	CallConfig  map[string]string `json:"call_config,omitempty"`
	Structs     map[string]Arc32StructDef `json:"structs,omitempty"`
	ReadOnly    bool `json:"read_only,omitempty"`
	DefaultArgs map[string]Arc32DefaultArg `json:"default_args,omitempty"`
}

// Arc32StructDef defines struct fields in ARC-32 format.
type Arc32StructDef struct {
	Elements [][]string `json:"elements"`
}

// Arc32DefaultArg represents a default argument value in ARC-32.
type Arc32DefaultArg struct {
	Source string `json:"source"`
	Data   json.RawMessage `json:"data"`
}

// Arc32Source contains the TEAL source in ARC-32 format.
type Arc32Source struct {
	Approval string `json:"approval"`
	Clear    string `json:"clear"`
}

// Arc32Schema contains the state schema in ARC-32 format.
type Arc32Schema struct {
	Global Arc32SchemaValues `json:"global"`
	Local  Arc32SchemaValues `json:"local"`
}

// Arc32SchemaValues defines ints and bytes for state schema.
type Arc32SchemaValues struct {
	Ints  uint64 `json:"num_uints"`
	Bytes uint64 `json:"num_byte_slices"`
}

// Arc32State contains state information in ARC-32 format.
type Arc32State struct {
	Global map[string]Arc32StateValue `json:"global"`
	Local  map[string]Arc32StateValue `json:"local"`
}

// Arc32StateValue represents a state value in ARC-32 format.
type Arc32StateValue struct {
	Type        string `json:"type"`
	Key         string `json:"key"`
	Desc        string `json:"descr,omitempty"`
}

// Arc32ToArc56 converts an ARC-32 application specification to an ARC-56 contract.
func Arc32ToArc56(data []byte) (*Arc56Contract, error) {
	var spec Arc32AppSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to parse ARC-32 spec: %w", err)
	}

	contract := &Arc56Contract{
		Name:    spec.Contract.Name,
		Desc:    spec.Contract.Desc,
		Arcs:    []int{32},
		Structs: make(map[string][]StructField),
		State: Arc56State{
			Schema: StateSchema{
				Global: SchemaValues{Ints: spec.Schema.Global.Ints, Bytes: spec.Schema.Global.Bytes},
				Local:  SchemaValues{Ints: spec.Schema.Local.Ints, Bytes: spec.Schema.Local.Bytes},
			},
			Keys: StateKeys{
				Global: make(map[string]StateKeyDef),
				Local:  make(map[string]StateKeyDef),
				Box:    make(map[string]StateKeyDef),
			},
			Maps: StateMaps{
				Global: make(map[string]StateMapDef),
				Local:  make(map[string]StateMapDef),
				Box:    make(map[string]StateMapDef),
			},
		},
		BareActions: BareActions{
			Create: []string{},
			Call:   []string{},
		},
		Source: &AppSource{
			Approval: base64.StdEncoding.EncodeToString([]byte(spec.Source.Approval)),
			Clear:    base64.StdEncoding.EncodeToString([]byte(spec.Source.Clear)),
		},
	}

	// Convert methods
	for _, m := range spec.Contract.Methods {
		method := Arc56Method{
			Name: m.Name,
			Desc: m.Desc,
			Returns: Arc56Return{
				Type: m.Returns.Type,
			},
			Actions: MethodActions{
				Create: []string{},
				Call:   []string{},
			},
		}

		for _, a := range m.Args {
			method.Args = append(method.Args, Arc56Arg{
				Type: a.Type,
				Name: a.Name,
				Desc: a.Desc,
			})
		}

		// Apply hints
		sig := m.GetSignature()
		if hint, ok := spec.Hints[sig]; ok {
			method.Readonly = hint.ReadOnly
			if cc, ok := hint.CallConfig["no_op"]; ok && cc != "NEVER" {
				if cc == "CREATE" || cc == "ALL" {
					method.Actions.Create = append(method.Actions.Create, "NoOp")
				}
				if cc == "CALL" || cc == "ALL" {
					method.Actions.Call = append(method.Actions.Call, "NoOp")
				}
			}
			if cc, ok := hint.CallConfig["opt_in"]; ok && cc != "NEVER" {
				if cc == "CREATE" || cc == "ALL" {
					method.Actions.Create = append(method.Actions.Create, "OptIn")
				}
				if cc == "CALL" || cc == "ALL" {
					method.Actions.Call = append(method.Actions.Call, "OptIn")
				}
			}
			if cc, ok := hint.CallConfig["close_out"]; ok && cc != "NEVER" {
				if cc == "CALL" || cc == "ALL" {
					method.Actions.Call = append(method.Actions.Call, "CloseOut")
				}
			}
			if cc, ok := hint.CallConfig["update_application"]; ok && cc != "NEVER" {
				if cc == "CALL" || cc == "ALL" {
					method.Actions.Call = append(method.Actions.Call, "UpdateApplication")
				}
			}
			if cc, ok := hint.CallConfig["delete_application"]; ok && cc != "NEVER" {
				if cc == "CALL" || cc == "ALL" {
					method.Actions.Call = append(method.Actions.Call, "DeleteApplication")
				}
			}

			// Convert structs from hints
			for name, structDef := range hint.Structs {
				if _, exists := contract.Structs[name]; !exists {
					fields := make([]StructField, len(structDef.Elements))
					for i, elem := range structDef.Elements {
						if len(elem) >= 2 {
							fields[i] = StructField{Name: elem[0], Type: elem[1]}
						}
					}
					contract.Structs[name] = fields
				}
			}
		}

		contract.Methods = append(contract.Methods, method)
	}

	// Convert bare call config
	for action, config := range spec.BareCallConfig {
		if config == "NEVER" {
			continue
		}
		onCompletion := arc32ActionToOnCompletion(action)
		if onCompletion == "" {
			continue
		}
		if config == "CREATE" || config == "ALL" {
			contract.BareActions.Create = append(contract.BareActions.Create, onCompletion)
		}
		if config == "CALL" || config == "ALL" {
			contract.BareActions.Call = append(contract.BareActions.Call, onCompletion)
		}
	}

	// Convert state keys
	if spec.State != nil {
		for name, sv := range spec.State.Global {
			keyType := "AVMUint64"
			if sv.Type == "bytes" {
				keyType = "AVMBytes"
			}
			contract.State.Keys.Global[name] = StateKeyDef{
				KeyType:   "AVMString",
				ValueType: keyType,
				Key:       base64.StdEncoding.EncodeToString([]byte(sv.Key)),
				Desc:      sv.Desc,
			}
		}
		for name, sv := range spec.State.Local {
			keyType := "AVMUint64"
			if sv.Type == "bytes" {
				keyType = "AVMBytes"
			}
			contract.State.Keys.Local[name] = StateKeyDef{
				KeyType:   "AVMString",
				ValueType: keyType,
				Key:       base64.StdEncoding.EncodeToString([]byte(sv.Key)),
				Desc:      sv.Desc,
			}
		}
	}

	return contract, nil
}

func arc32ActionToOnCompletion(action string) string {
	switch action {
	case "no_op":
		return "NoOp"
	case "opt_in":
		return "OptIn"
	case "close_out":
		return "CloseOut"
	case "update_application":
		return "UpdateApplication"
	case "delete_application":
		return "DeleteApplication"
	default:
		return ""
	}
}
