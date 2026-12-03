package sqlca

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/civet148/log/v2"
	types2 "github.com/civet148/sqlca/v3/internal/types"
	"github.com/jmoiron/sqlx"
)

type queryInterfaceType int

const (
	queryInterface_Unknown queryInterfaceType = 0
	queryInterface_String  queryInterfaceType = 1
	queryInterface_Map     queryInterfaceType = 2
	queryInterface_Sqlca   queryInterfaceType = 3
)

func NewSqlClause(fmts string, args ...any) *types2.SqlClauseValue {
	return types2.NewSqlClauseValue(fmts, args...)
}

// convertCamelToSnake converts a CamelCase string to snake_case
func convertCamelToSnake(s string) string {
	// 使用正则表达式匹配大写字母前的所有字符
	re := regexp.MustCompile("([A-Z])")
	// 将匹配到的大写字母替换为下划线加小写字母
	snake := re.ReplaceAllString(s, "_$1")
	// 将字符串转换为小写并去掉开头的下划线
	return strings.ToLower(strings.TrimPrefix(snake, "_"))
}

// checkTruth check string true or not
func checkTruth(vals ...string) bool {
	for _, val := range vals {
		if val != "" && !strings.EqualFold(val, "false") {
			return true
		}
	}
	return false
}

func parseTagSetting(str string, sep string) map[string]string {
	settings := map[string]string{}
	names := strings.Split(str, sep)

	for i := 0; i < len(names); i++ {
		j := i
		if len(names[j]) > 0 {
			for {
				if names[j][len(names[j])-1] == '\\' {
					i++
					names[j] = names[j][0:len(names[j])-1] + sep + names[i]
					names[i] = ""
				} else {
					break
				}
			}
		}

		values := strings.Split(names[j], ":")
		k := strings.TrimSpace(strings.ToUpper(values[0]))

		if len(values) >= 2 {
			settings[k] = strings.Join(values[1:], ":")
		} else if k != "" {
			settings[k] = k
		}
	}

	return settings
}

func toString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case int:
		return strconv.FormatInt(int64(v), 10)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	}
	return ""
}

func parseQueryInterface(query interface{}) queryInterfaceType {
	switch query.(type) {
	case map[string]interface{}:
		return queryInterface_Map
	case string:
		return queryInterface_String
	default:
		if _, ok := query.(*Engine); ok {
			return queryInterface_Sqlca
		}
	}
	return queryInterface_Unknown
}

func isQuestionPlaceHolder(query string, args ...interface{}) bool {
	count := strings.Count(query, "?")
	if count > 0 {
		if count != len(args) {
			log.Warnf("question placeholder count %d not equal args count %d", count, len(args))
			return true
		}
		return true
	}
	return false
}

type StringBuilder struct {
	builder strings.Builder
	args    []any
}

func NewStringBuilder() *StringBuilder {
	return &StringBuilder{}
}

func (s *StringBuilder) Append(query string, args ...any) *StringBuilder {
	var strQuery string
	if isQuestionPlaceHolder(query, args...) { //question placeholder exist
		query = strings.Replace(query, "?", "%v", -1) + " "
		s.builder.WriteString(query)
		s.args = append(s.args, args...)
	} else {
		strQuery = " " + fmt.Sprintf(query, args...) + " "
	}
	s.builder.WriteString(strQuery)
	return s
}

func (s *StringBuilder) String() string {
	return fmt.Sprintf(s.builder.String(), s.args...)
}

func (s *StringBuilder) Args() []interface{} {
	return s.args
}

func indirectValue(v any, isClauses ...bool) any {
	var isClauseVal bool
	if len(isClauses) > 0 {
		isClauseVal = isClauses[0]
	}

	if v == nil {
		return types2.SqlNull{}
	}

	value := reflect.ValueOf(v)
	// 循环处理指针，直到获取到非指针的值
	for value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return types2.SqlNull{}
		}
		value = value.Elem()
	}

	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return int64(value.Uint())
	case reflect.Float32, reflect.Float64:
		return value.Float()
	case reflect.String:
		return value.String()
	case reflect.Struct:
		if valuer, ok := value.Interface().(driver.Valuer); ok {
			result, err := valuer.Value()
			if err == nil {
				return result
			}
		} else {
			if t, ok := value.Interface().(time.Time); !ok { //if struct is not time.Time type then convert to JSON string
				data, err := json.Marshal(value.Interface())
				if err == nil {
					return string(data)
				}
			} else {
				return t.Format(time.RFC3339)
			}
		}
	case reflect.Slice, reflect.Array:
		if !isClauseVal {
			data, err := json.Marshal(value.Interface())
			if err == nil {
				return string(data)
			}
		} else {
			var vars []any
			var val = reflect.ValueOf(v)
			n := val.Len()
			for i := 0; i < n; i++ {
				vars = append(vars, indirectValue(val.Index(i).Interface()))
			}
			return vars
		}
	case reflect.Map:
		data, err := json.Marshal(value.Interface())
		if err == nil {
			return string(data)
		}
	}
	return v
}

func quotedValue(v any) (sv string) {
	val := reflect.ValueOf(v)
	val = reflect.Indirect(val)

	if valuer, ok := val.Interface().(driver.Valuer); ok {
		result, _ := valuer.Value()
		return fmt.Sprintf("%v", result)
	}
	var ok bool
	switch val.Kind() {
	case reflect.String:
		sv = fmt.Sprintf("'%v'", v.(string))
	case reflect.Struct:
		sv, ok = quotedStruct(v)
		if !ok {
			sv = fmt.Sprintf("'%v'", indirectValue(v))
		}
	default:
		sv = fmt.Sprintf("'%v'", indirectValue(v))
	}
	return sv
}

func quotedStruct(v any) (sv string, ok bool) {
	val := reflect.ValueOf(v)
	val = reflect.Indirect(val)
	switch s := val.Interface().(type) {
	case types2.Expr:
		return s.RawSQL(), true
	case types2.SqlNull:
		return s.String(), true
	case types2.SqlClauseValue:
		return s.String(), true
	}
	return sv, false
}

// 展开数组
func expandSqlxSlice(query string, args ...any) (string, []any) {
	query, args, _ = sqlx.In(query, args...)
	return query, args
}

func canUnmarshalJson(v string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(v), &js) == nil
}

// ConvertPtr 返回任意类型的指针
func ConvertPtr[T any](v T) *T {
	return &v
}

// ConvertVal 返回指针指向的值，如果指针为nil则返回类型的零值
func ConvertVal[T any](v *T) (ret T) {
	if v == nil {
		return
	}
	return *v
}

func SurroundBackticks(s string) string {
	return fmt.Sprintf("`%s`", s)
}

func JsonValue(l interface{}) (driver.Value, error) {
	bytes, err := json.Marshal(l)
	return string(bytes), err
}

func JsonScan(input interface{}, l interface{}) (err error) {
	switch value := input.(type) {
	case string:
		if value == "" {
			return
		}
		err = json.Unmarshal([]byte(value), l)
	case []byte:
		if len(value) == 0 {
			return
		}
		err = json.Unmarshal(value, l)
	default:
		err = errors.New("not supported type")
	}
	return
}

type KindPointerSlice[T any] []*T

func (KindPointerSlice[T]) GormDataType() string {
	return "json"
}
func (k *KindPointerSlice[T]) Scan(v any) error {
	return JsonScan(v, k)
}
func (c KindPointerSlice[T]) Value() (driver.Value, error) {
	return JsonValue(c)
}

type KindBaseSlice[T any] []T

func (KindBaseSlice[T]) GormDataType() string {
	return "json"
}
func (k *KindBaseSlice[T]) Scan(v any) error {
	return JsonScan(v, k)
}
func (c KindBaseSlice[T]) Value() (driver.Value, error) {
	return JsonValue(c)
}

func getMachineIdFunc() func() (uint16, error) {
	id, err := machineID()
	if id == 0 || err != nil {
		return nil
	}
	return machineID
}

// machineID 用主机名(k8s pod 名)哈希截断16位作为实例标识。
// 默认实现取 pod IP 低16位, 集群 pod CIDR 跨 /16 或 hostNetwork 共享节点IP时,
// 不同实例会得到相同 machineID, 同一 10ms tick 内序列号相同即生成重复ID。
func machineID() (uint16, error) {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return 0, nil
	}
	return hashMachineID(host), nil
}

func hashMachineID(host string) uint16 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(host))
	return uint16(h.Sum32())
}

// Unwind方法，当用户传入的v是slice则自动转为[]any返回，否则直接返回[]any{v}
func Unwind(v any) (list []any) {
	if v == nil {
		return []any{}
	}

	// 使用反射来检查类型
	val := reflect.ValueOf(v)

	// 如果是切片或数组，将其元素展开
	if val.Kind() == reflect.Slice || val.Kind() == reflect.Array {
		length := val.Len()
		list = make([]any, length)
		for i := 0; i < length; i++ {
			list[i] = val.Index(i).Interface()
		}
		return list
	}

	// 如果不是切片，直接包装成单元素切片返回
	return []any{v}
}
