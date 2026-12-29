package interval

import (
	"cmp"
	"encoding/json"
	"testing"
)

type jsonComparableBoundary struct {
	Value  int
	Labels []string
}

func (boundary jsonComparableBoundary) Compare(other jsonComparableBoundary) int {
	return cmp.Compare(boundary.Value, other.Value)
}

func TestIntervalOrderedUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
		want Interval[string]
	}{
		{
			name: "commas",
			body: `("aaa,bbb","bbb,ccc")`,
			want: Must(Open("aaa,bbb"), Open("bbb,ccc")),
		},
		{
			name: "escaped characters",
			body: `["a\"b,c\\d","z\\\"x,y"]`,
			want: Must(Closed("a\"b,c\\d"), Closed("z\\\"x,y")),
		},
		{
			name: "empty strings",
			body: `["",""]`,
			want: Singleton(""),
		},
		{
			name: "infinity as strings",
			body: `["+inf","-inf"]`,
			want: Must(Closed("+inf"), Closed("-inf")),
		},
		{
			name: "left unbounded",
			body: `(-inf,"b,c"]`,
			want: LeftUnbounded(Closed("b,c")),
		},
		{
			name: "right unbounded",
			body: `["a,b",+inf)`,
			want: RightUnbounded(Closed("a,b")),
		},
		{
			name: "unbounded",
			body: `(-inf,+inf)`,
			want: Unbounded[string](),
		},
		{
			name: "empty",
			body: `()`,
			want: Empty[string](),
		},
		{
			name: "whitespace",
			body: ` [ "a,b" , "c,d" ) `,
			want: Must(Closed("a,b"), Open("c,d")),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := json.Marshal(test.body)
			if err != nil {
				t.Fatal(err)
			}
			var got intervalOrdered[string]
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if !got.Equal(test.want) {
				t.Errorf("Unmarshal() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestIntervalOrderedUnmarshalJSONInvalid(t *testing.T) {
	for _, body := range []string{
		`["a" "b"]`, `["a",]`, `[,"b"]`, `["a","b","c"]`,
		`["a","b" trailing]`, `["unterminated,"b"]`, `[-infinity,"b"]`,
		`["z","a"]`, `("a","a"]`, `{"a","b"}`,
	} {
		t.Run(body, func(t *testing.T) {
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			got := intervalOrdered[string]{from: &endpoint[string]{value: "original"}, to: &endpoint[string]{value: "original"}, isNotEmpty: true}
			if err := json.Unmarshal(data, &got); err == nil {
				t.Fatal("Unmarshal() succeeded, want error")
			}
			if !got.Equal(Singleton("original")) {
				t.Errorf("Unmarshal() modified receiver on error: %v", got)
			}
		})
	}
}

func TestIntervalOrderedUnmarshalJSONNumbers(t *testing.T) {
	data, err := json.Marshal(`[1,42)`)
	if err != nil {
		t.Fatal(err)
	}
	var got intervalOrdered[int]
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if want := Must(Closed(1), Open(42)); !got.Equal(want) {
		t.Errorf("Unmarshal() = %v, want %v", got, want)
	}
}

func TestIntervalJSONRoundTrip(t *testing.T) {
	t.Run("ordered string", func(t *testing.T) {
		want := Must(Open("a,\"quoted\""), Closed("z,\\path"))
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var got intervalOrdered[string]
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(want) {
			t.Errorf("round trip = %v, want %v", got, want)
		}
	})
	t.Run("comparable object", func(t *testing.T) {
		start := jsonComparableBoundary{Value: 1, Labels: []string{"a,b", "c"}}
		end := jsonComparableBoundary{Value: 2, Labels: []string{"d", "e,f"}}
		want := MustComparable(Closed(start), Open(end))
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var got intervalComparable[jsonComparableBoundary]
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(want) {
			t.Errorf("round trip = %v, want %v", got, want)
		}
		if len(got.from.value.Labels) != 2 || got.from.value.Labels[0] != "a,b" ||
			len(got.to.value.Labels) != 2 || got.to.value.Labels[1] != "e,f" {
			t.Errorf("round trip lost boundary data: %+v, %+v", got.from.value, got.to.value)
		}
	})
}
