package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/fxamacker/cbor/v2"
)

func mustDecodeHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		log.Fatal(err)
	}
	return b
}

// Helper to print JSON nicely
func printJSON(label string, v interface{}) {
	j, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(label)
	fmt.Println(string(j))
	fmt.Println()
}

// Recursively decode CBOR bytes or nested structures
func decodeCBOR(data []byte) interface{} {
	var out interface{}
	if err := cbor.Unmarshal(data, &out); err != nil {
		log.Fatal("CBOR decode failed:", err)
	}

	switch v := out.(type) {
	case map[interface{}]interface{}:
		mapped := make(map[string]interface{})
		for key, val := range v {
			kstr := fmt.Sprintf("%v", key)
			mapped[kstr] = walkValue(val)
		}
		return mapped
	case map[string]interface{}:
		for key, val := range v {
			v[key] = walkValue(val)
		}
		return v
	case []interface{}:
		for i := range v {
			v[i] = walkValue(v[i])
		}
		return v
	default:
		return out
	}
}

// Convert nested byte slices to hex and recurse into arrays/maps
func walkValue(val interface{}) interface{} {
	switch t := val.(type) {
	case []byte:
		var nested interface{}
		if err := cbor.Unmarshal(t, &nested); err == nil {
			return decodeCBOR(t)
		}
		return fmt.Sprintf("0x%s", hex.EncodeToString(t))
	case map[interface{}]interface{}:
		mapped := make(map[string]interface{})
		for key, v := range t {
			kstr := fmt.Sprintf("%v", key)
			mapped[kstr] = walkValue(v)
		}
		return mapped
	case []interface{}:
		for i := range t {
			t[i] = walkValue(t[i])
		}
		return t
	default:
		return t
	}
}

func main() {

	// Update this with your aztec data hex string
	dataHex := `a2617641...`

	data := mustDecodeHex(dataHex)

	// --- Step 1: decode outer CBOR map ---
	var outer map[string]interface{}
	if err := cbor.Unmarshal(data, &outer); err != nil {
		log.Fatal(err)
	}

	printJSON("Outer CBOR Map:", outer)

	// --- Step 2: print 'v' ---
	if v, ok := outer["v"]; ok {
		printJSON(`"v" (Version)`, v)
	}

	// --- Step 3: decode 'p' (payload) ---
	payloadBytes, ok := outer["p"].([]byte)
	if !ok {
		log.Fatal("'p' is not a byte slice")
	}

	var payload []interface{}
	if err := cbor.Unmarshal(payloadBytes, &payload); err != nil {
		log.Fatal(err)
	}
	printJSON(`"p" (CBOR Array)`, payload)

	// --- Step 4: extract array elements ---
	if len(payload) >= 3 {
		// Header Map
		if headerMap, ok := payload[0].(map[string]interface{}); ok {
			printJSON("Header Map", headerMap)
		}

		// Ticket Bundle (inner CBOR bytes)
		if ticketBytes, ok := payload[1].([]byte); ok {
			ticketDecoded := decodeCBOR(ticketBytes)
			printJSON("Ticket Bundle (decoded)", ticketDecoded)
		}

		// Device Signature (bytes)
		if sigBytes, ok := payload[2].([]byte); ok {
			fmt.Println("Device Signature (raw bytes, hex):")
			fmt.Println(hex.EncodeToString(sigBytes))
			fmt.Println()
		}
	}
}
