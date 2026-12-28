package test

import (
	"encoding/json"
	"testing"

	gen "github.com/a-h/generate/test/additionalPropertiesMarshal_gen"
)

func TestMarshalOmitEmpty(t *testing.T) {
	for _, tt := range []struct {
		value interface{}
		want  string
	}{
		{&gen.ApTrueProp{}, `{}`},
		{&gen.ApTrueProp{Stuff: "xyz"}, `{"stuff":"xyz"}`},
		{&gen.ApTrueProp{AdditionalProperties: map[string]interface{}{"extra": 1}}, `{"extra":1}`},
		{&gen.ApTrueProp{Stuff: "xyz", AdditionalProperties: map[string]interface{}{"extra": 1}}, `{"stuff":"xyz","extra":1}`},
		{&gen.ApTrueReqProp{}, `{"stuff":""}`},
	} {
		got, err := json.Marshal(tt.value)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tt.want {
			t.Errorf("Marshal(%#v) = %s, want %s", tt.value, got, tt.want)
		}
	}
}
