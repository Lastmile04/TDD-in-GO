package walk

import (
	"reflect"
)

func walk(x any, fn func(input string)) {
	visited := make(map[uintptr]bool)

	var walkValue func(value reflect.Value)
	walkValue = func(value reflect.Value) {
		val := getValue(value.Interface(), visited)
		if !val.IsValid() {
			return
		}

		switch val.Kind() {
		case reflect.String:
			fn(val.String())

		case reflect.Struct:
			for i := 0; i < val.NumField(); i++ {
				walkValue(val.Field(i))
			}

		case reflect.Slice, reflect.Array:
			for i := 0; i < val.Len(); i++ {
				walkValue(val.Index(i))
			}

		case reflect.Map:
			for _, key := range val.MapKeys() {
				walkValue(val.MapIndex(key))
			}

		case reflect.Chan:
			for {
				if v, ok := val.Recv(); ok {
					walkValue(v)
				} else {
					break
				}
			}

		case reflect.Func:
			valFnResult := val.Call(nil)
			for _, res := range valFnResult {
				walkValue(res)
			}
		}
	}
	walkValue(reflect.ValueOf(x))

}

func getValue(x any, visited map[uintptr]bool) reflect.Value {
	val := reflect.ValueOf(x)

	if !val.IsValid() {
		return val
	}

	switch val.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if val.IsNil() {
			return reflect.Value{}
		}
	}

	for val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return reflect.Value{}
		}
		ptr := val.Pointer()
		if visited[ptr] {
			return reflect.Value{}
		}
		visited[ptr] = true
		val = val.Elem()
	}

	return val
}
