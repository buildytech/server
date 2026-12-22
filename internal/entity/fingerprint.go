package entity

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// FingerprintV3 computes the canonical Entity v3 fingerprint ("3:<sha256hex>"),
// byte-identical to smarty-cab/entity and buildytech/chat.
func FingerprintV3(raw json.RawMessage) (string, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return "", errors.New("empty entity model")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var parsed any
	if err := dec.Decode(&parsed); err != nil {
		return "", fmt.Errorf("decode entity model: %w", err)
	}

	root, ok := parsed.(map[string]any)
	if !ok {
		return "", errors.New("entity model must be a JSON object")
	}
	cols, ok := root["collections"].([]any)
	if !ok {
		return "", errors.New("entity model must contain collections array")
	}

	delete(root, "$schema")

	sortByStringKey(cols, "name")
	for _, c := range cols {
		if cm, ok := c.(map[string]any); ok {
			normalizeCollection(cm)
		}
	}

	canonical, err := marshalCanonical(root)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return "3:" + hex.EncodeToString(sum[:]), nil
}

func normalizeCollection(col map[string]any) {
	delete(col, "title")
	for _, key := range []string{"timestamps", "versioned", "singleton"} {
		if b, ok := col[key].(bool); ok && !b {
			delete(col, key)
		}
	}

	if idxs, ok := col["indexes"].([]any); !ok || len(idxs) == 0 {
		delete(col, "indexes")
	} else {
		for _, item := range idxs {
			if im, ok := item.(map[string]any); ok {
				if b, ok := im["unique"].(bool); ok && !b {
					delete(im, "unique")
				}
			}
		}
		sort.SliceStable(idxs, func(i, j int) bool {
			return joinIndexFields(idxs[i]) < joinIndexFields(idxs[j])
		})
	}

	if fields, ok := col["fields"].([]any); ok {
		for _, f := range fields {
			fm, ok := f.(map[string]any)
			if !ok {
				continue
			}
			delete(fm, "title")
			for _, key := range []string{"required", "nullable", "unique"} {
				if b, ok := fm[key].(bool); ok && !b {
					delete(fm, key)
				}
			}
			if isZeroNumber(fm["minLength"]) {
				delete(fm, "minLength")
			}
			if opts, ok := fm["options"].([]any); ok {
				sortByStringKey(opts, "value")
				for _, opt := range opts {
					if om, ok := opt.(map[string]any); ok {
						delete(om, "label")
					}
				}
			}
		}
		sortByStringKey(fields, "name")
	}
}

func sortByStringKey(items []any, key string) {
	sort.SliceStable(items, func(i, j int) bool {
		return stringProp(items[i], key) < stringProp(items[j], key)
	})
}

func stringProp(v any, key string) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func joinIndexFields(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	arr, ok := m["fields"].([]any)
	if !ok {
		return ""
	}
	parts := make([]string, 0, len(arr))
	for _, elem := range arr {
		parts = append(parts, fmt.Sprint(elem))
	}
	return strings.Join(parts, ",")
}

func isZeroNumber(v any) bool {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return err == nil && f == 0
	case float64:
		return n == 0
	case int:
		return n == 0
	default:
		return false
	}
}

func marshalCanonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeCanonical(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeCanonical(buf *bytes.Buffer, v any) error {
	switch val := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeJSONPrimitive(buf, k); err != nil {
				return err
			}
			buf.WriteByte(':')
			if err := writeCanonical(buf, val[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
		return nil
	case []any:
		buf.WriteByte('[')
		for i, elem := range val {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, elem); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
		return nil
	default:
		return writeJSONPrimitive(buf, val)
	}
}

func writeJSONPrimitive(buf *bytes.Buffer, v any) error {
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	b := bytes.TrimSuffix(tmp.Bytes(), []byte{'\n'})
	buf.Write(b)
	return nil
}
