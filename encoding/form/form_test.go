package form

import (
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type formValue string

func (v *formValue) UnmarshalForm(values []string) error {
	*v = formValue(strings.Join(values, ","))
	return nil
}

func TestUnmarshal(t *testing.T) {
	type formValues struct {
		Custom  formValue `form:"custom"`
		Default string    `form:"default"`
	}

	var got formValues
	err := Unmarshal(url.Values{
		"custom":  {"first", "second"},
		"default": {"value"},
	}, &got)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Custom != "first,second" {
		t.Fatalf("expected custom value %q, got %q", "first,second", got.Custom)
	}
	if got.Default != "value" {
		t.Fatalf("expected default value %q, got %q", "value", got.Default)
	}
}

func TestUnmarshalScalarValues(t *testing.T) {
	type Count uint16
	type fields struct {
		Delta   int8
		Count   Count
		Ratio   float32
		Enabled bool
	}
	var got fields
	values := url.Values{
		"Delta":   {"-128"},
		"Count":   {"65535"},
		"Ratio":   {"1.25"},
		"Enabled": {"true"},
	}
	if err := Unmarshal(values, &got); err != nil {
		t.Fatal(err)
	}
	want := fields{Delta: -128, Count: 65535, Ratio: 1.25, Enabled: true}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	for key := range values {
		values.Set(key, "")
	}
	if err := Unmarshal(values, &got); err != nil {
		t.Fatal(err)
	}
	if got != (fields{}) {
		t.Fatalf("expected empty values to clear all fields, got %+v", got)
	}
}

func TestUnmarshalNumericOverflow(t *testing.T) {
	for key, value := range map[string]string{"Delta": "128", "Count": "65536", "Ratio": "1e39"} {
		var got struct {
			Delta int8
			Count uint16
			Ratio float32
		}
		err := Unmarshal(url.Values{key: {value}}, &got)
		if !errors.Is(err, strconv.ErrRange) {
			t.Errorf("%s=%s: got %v, want a range error", key, value, err)
		}
	}
}

func TestUnmarshalDefinedStringSlice(t *testing.T) {
	type Tag string
	var got struct {
		Tags []Tag `form:"tags"`
	}
	values := url.Values{"tags": {"first", "", "second"}}
	if err := Unmarshal(values, &got); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []Tag{"first", "", "second"}; !slices.Equal(got.Tags, want) {
		t.Fatalf("got tags %q, want %q", got.Tags, want)
	}
}

func TestUnmarshalSkipsUnexportedFields(t *testing.T) {
	type formValues struct {
		Visible string `form:"visible"`
		hidden  string `form:"hidden"`
	}

	got := formValues{hidden: "original"}
	err := Unmarshal(url.Values{
		"visible": {"decoded"},
		"hidden":  {"must-not-be-decoded"},
	}, &got)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Visible != "decoded" {
		t.Fatalf("expected visible field %q, got %q", "decoded", got.Visible)
	}
	if got.hidden != "original" {
		t.Fatalf("expected unexported field to remain unchanged, got %q", got.hidden)
	}
}
