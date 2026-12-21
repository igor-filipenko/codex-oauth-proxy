package server

import (
    "reflect"
    "strings"
    "testing"
)

func TestFunctionCallIDNormalizationEndpoints(t *testing.T) {
    short := strings.Repeat("s", 63)
    boundary := strings.Repeat("b", 64)
    prefix := strings.Repeat("p", 64)
    ids := []string{short, boundary, prefix + "a", prefix + "b"}
    var chatMessages, responseItems []interface{}
    for _, id := range ids {
        chatMessages = append(chatMessages,
            map[string]interface{}{"role": "assistant", "tool_calls": []interface{}{map[string]interface{}{"id": id, "function": map[string]interface{}{"name": "f", "arguments": "{}"}}}},
            map[string]interface{}{"role": "tool", "tool_call_id": id, "content": "result"},
        )
        responseItems = append(responseItems,
            map[string]interface{}{"type": "function_call", "call_id": id, "name": "f", "arguments": "{}"},
            map[string]interface{}{"type": "function_call_output", "call_id": id, "output": "result"},
        )
    }
    other := map[string]interface{}{"type": "custom", "call_id": prefix + "other", "payload": "unchanged"}
    responseItems = append(responseItems, other, "opaque")
    chatBody := buildCodexRequestBody(map[string]interface{}{"messages": chatMessages}, nil)
    nativeBody := map[string]interface{}{"input": responseItems}
    transformResponsesRequestBody(nativeBody, "", "", nil)
    chat := chatBody["input"].([]interface{})
    native := nativeBody["input"].([]interface{})
    seen := map[string]bool{}
    for i, original := range ids {
        chatCall := chat[2*i].(map[string]interface{})["call_id"].(string)
        chatOutput := chat[2*i+1].(map[string]interface{})["call_id"].(string)
        nativeCall := native[2*i].(map[string]interface{})["call_id"].(string)
        nativeOutput := native[2*i+1].(map[string]interface{})["call_id"].(string)
        if chatCall != chatOutput || chatCall != nativeCall || chatCall != nativeOutput {
            t.Fatalf("inconsistent IDs for case %d: %q %q %q %q", i, chatCall, chatOutput, nativeCall, nativeOutput)
        }
        if len(chatCall) > 64 || (len(original) <= 64 && chatCall != original) || (len(original) > 64 && chatCall == original) {
            t.Errorf("invalid normalization for case %d: %q", i, chatCall)
        }
        if seen[chatCall] { t.Errorf("duplicate normalized ID %q", chatCall) }
        seen[chatCall] = true
    }
    if !reflect.DeepEqual(native[len(native)-2], map[string]interface{}{"type": "custom", "call_id": prefix + "other", "payload": "unchanged"}) || native[len(native)-1] != "opaque" {
        t.Errorf("unrelated items changed: %#v", native[len(native)-2:])
    }
}
