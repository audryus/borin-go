package logger

import (
	"os"
	"reflect"
	"strings"
	"sync"

	"github.com/rs/zerolog"
)

const projectCallerSkipFrameCount = 3

type log struct {
	logger zerolog.Logger
}

// HideWrapper is the type that implements zerolog.LogObjectMarshaler.
// It wraps any struct to apply reflection logic.
type HideWrapper struct {
	Obj any
}

var _ Logger = (*log)(nil)

func New(levelStr string) Logger {
	level := parseLevel(levelStr)

	ctx := zerolog.New(os.Stdout).
		Level(level).
		With().
		Timestamp()

	return log{logger: ctx.Logger()}
}

func parseLevel(levelStr string) zerolog.Level {
	switch strings.ToLower(levelStr) {
	case "error":
		return zerolog.ErrorLevel
	case "warn":
		return zerolog.WarnLevel
	case "debug":
		return zerolog.DebugLevel
	default:
		return zerolog.InfoLevel
	}
}

func (l log) With(fields ...Field) Logger {
	ctx := l.logger.With()
	for _, f := range fields {
		ctx = ctx.Any(f.Key, f.Value)
	}
	return log{logger: ctx.Logger()}
}

func (l log) Info(message string, fields ...Field) {
	l.log(zerolog.InfoLevel, message, fields...)
}

func (l log) Debug(message string, fields ...Field) {
	l.log(zerolog.DebugLevel, message, fields...)
}

func (l log) Warn(message string, fields ...Field) {
	l.log(zerolog.WarnLevel, message, fields...)
}

func (l log) Error(message string, fields ...Field) {
	l.log(zerolog.ErrorLevel, message, fields...)
}

func Struct(key string, val any) Field {
	return Field{Key: key, Value: HideWrapper{Obj: val}}
}

func String(key, val string) Field {
	return Field{Key: key, Value: val}
}

func Int(key string, val int) Field {
	return Field{Key: key, Value: val}
}

func Bool(key string, val bool) Field {
	return Field{Key: key, Value: val}
}

func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

func (l log) log(level zerolog.Level, message string, fields ...Field) {
	var event *zerolog.Event

	switch level {
	case zerolog.ErrorLevel:
		event = l.logger.Error()
	case zerolog.DebugLevel:
		event = l.logger.Debug()
	case zerolog.WarnLevel:
		event = l.logger.Warn()
	default:
		event = l.logger.Info()
	}

	// Add caller information with skip frame to show the actual caller
	event = event.CallerSkipFrame(projectCallerSkipFrameCount)

	for _, f := range fields {
		event = event.Any(f.Key, f.Value)
	}

	event.Msg(message)
}

// fieldInfo stores cached metadata for a struct field to avoid repeated reflection overhead.
type fieldInfo struct {
	Index   int
	Name    string
	HideTag string
}

var structCache sync.Map // cache for reflect.Type -> []fieldInfo

func getStructFields(typ reflect.Type) []fieldInfo {
	if cached, ok := structCache.Load(typ); ok {
		return cached.([]fieldInfo)
	}

	var fields []fieldInfo
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// 1. Check if field is exported (visible)
		// If PkgPath is not empty, the field is unexported
		if field.PkgPath != "" {
			continue
		}

		// Try getting the field name from JSON tag (default), or use real name
		fieldName := field.Tag.Get("json")
		switch fieldName {
		case "-", "":
			fieldName = field.Name
		default:
			// Remove options like 'omitempty'
			fieldName = strings.Split(fieldName, ",")[0]
		}

		hideTag := field.Tag.Get("hide")

		fields = append(fields, fieldInfo{
			Index:   i,
			Name:    fieldName,
			HideTag: hideTag,
		})
	}

	structCache.Store(typ, fields)
	return fields
}

// MarshalZerologObject is the method that Zerolog calls automatically.
// This is where reflection and data masking magic happens.
func (w HideWrapper) MarshalZerologObject(e *zerolog.Event) {
	val := reflect.ValueOf(w.Obj)

	// If it's a pointer, get the underlying value
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	// Ensure we are dealing with a struct
	if val.Kind() != reflect.Struct {
		// If not a struct (e.g., map or basic type), log as normal interface
		e.Interface("value", w.Obj)
		return
	}

	typ := val.Type()
	fields := getStructFields(typ)

	// Iterate over cached struct fields
	for _, f := range fields {
		fieldVal := val.Field(f.Index)

		switch f.HideTag {
		case "all":
			// Completely mask: place *** if string, else log normal
			if fieldVal.Kind() == reflect.String {
				e.Str(f.Name, "***")
			} else {
				e.Interface(f.Name, fieldVal.Interface())
			}

		case "text":
			// Mask text: half + 1 per word
			if fieldVal.Kind() == reflect.String {
				e.Str(f.Name, maskTextValue(fieldVal.String()))
			} else {
				e.Interface(f.Name, fieldVal.Interface())
			}
		case "card":
			// Mask card: keep last 4 characters
			if fieldVal.Kind() == reflect.String {
				str := fieldVal.String()
				if len(str) > 4 {
					e.Str(f.Name, str[len(str)-4:])
				} else {
					e.Str(f.Name, str)
				}
			} else {
				e.Interface(f.Name, fieldVal.Interface())
			}
		case "number":
			// Mask numbers: place 0 if numeric, else log normal
			if isNumber(fieldVal.Kind()) {
				e.Interface(f.Name, 0)
			} else {
				e.Interface(f.Name, fieldVal.Interface())
			}

		default:
			// Recursive Logic (Optional but recommended)
			// If field is another struct, call itself to mask internal data
			if fieldVal.Kind() == reflect.Struct {
				// Create temporary event to capture internal struct data
				dict := zerolog.Dict()
				HideWrapper{Obj: fieldVal.Interface()}.MarshalZerologObject(dict) // Recursion
				e.Dict(f.Name, dict)
			} else if fieldVal.Kind() == reflect.Pointer && !fieldVal.IsNil() && fieldVal.Elem().Kind() == reflect.Struct {
				// Handle struct pointers
				dict := zerolog.Dict()
				HideWrapper{Obj: fieldVal.Elem().Interface()}.MarshalZerologObject(dict)
				e.Dict(f.Name, dict)
			} else {
				// Normal log for fields without 'hide' tag
				e.Interface(f.Name, fieldVal.Interface())
			}
		}
	}
}

// Helper to check if kind is a number
func isNumber(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Uint64 || k == reflect.Float32 || k == reflect.Float64
}

// maskTextValue applies the rule: hides (half + 1) of each word.
// Keeps at least one character visible if the word has more than 1 letter.
func maskTextValue(s string) string {
	words := strings.Split(s, " ")
	for i, word := range words {
		runes := []rune(word)
		n := len(runes)
		if n == 0 {
			continue
		}

		hidden := n/2 + 1
		// Special rule: if hiding everything and there's more than 1 letter, leave the last one visible
		if n > 1 && hidden >= n {
			hidden = n - 1
		}

		masked := make([]rune, n)
		for j := 0; j < n; j++ {
			if j < hidden {
				masked[j] = '*'
			} else {
				masked[j] = runes[j]
			}
		}
		words[i] = string(masked)
	}
	return strings.Join(words, " ")
}
