package sqlca

import (
	"reflect"

	"github.com/civet148/log/v2"
)

type BeforeQueryInterface interface {
	BeforeQueryData(db *Engine) error
}

type AfterQueryInterface interface {
	AfterQueryData(db *Engine, ok bool) error
}

type BeforeCreateInterface interface {
	BeforeCreateData(db *Engine) error
}

type AfterCreateInterface interface {
	AfterCreateData(db *Engine) error
}

type BeforeUpdateInterface interface {
	BeforeUpdateData(db *Engine) error
}

type AfterUpdateInterface interface {
	AfterUpdateData(db *Engine) error
}

type BeforeDeleteInterface interface {
	BeforeDeleteData(db *Engine) error
}

type AfterDeleteInterface interface {
	AfterDeleteData(db *Engine) error
}

type hookMethods struct {
	beforeQueries []BeforeQueryInterface  // before query
	beforeCreates []BeforeCreateInterface // before create
	beforeUpdates []BeforeUpdateInterface // before update
	beforeDeletes []BeforeDeleteInterface // before delete
	afterQueries  []AfterQueryInterface   // after query
	afterCreates  []AfterCreateInterface  // after create
	afterUpdates  []AfterUpdateInterface  // after update
	afterDeletes  []AfterDeleteInterface  // after delete
}

// 获取Hook方法
func getHookMethods(obj interface{}) *hookMethods {
	var methods = &hookMethods{}
	if obj == nil {
		return methods
	}
	typ := reflect.TypeOf(obj)
	val := reflect.ValueOf(obj)

	for {
		if typ.Kind() != reflect.Ptr { // pointer type
			break
		}
		typ = typ.Elem()
		val = val.Elem()
	}

	switch typ.Kind() {
	case reflect.Struct:
		{
			parseStructHookMethods(methods, typ, val)
		}
	case reflect.Slice:
		{
			for i := 0; i < val.Len(); i++ {
				elemVal := val.Index(i)
				elemTyp := elemVal.Type()
				if elemTyp.Kind() == reflect.Ptr {
					elemTyp = elemTyp.Elem()
					elemVal = elemVal.Elem()
				}
				if elemTyp.Kind() == reflect.Struct {
					parseStructHookMethods(methods, elemTyp, elemVal)
				}
			}
		}
	default:
		//log.Debugf("type -> %v can't get hooks", reflect.TypeOf(typ))
	}
	return methods
}

// parse struct fields
func parseStructHookMethods(methods *hookMethods, typ reflect.Type, val reflect.Value) {
	if !val.CanAddr() {
		//log.Warnf("type %v can't get address", typ)
		return
	}
	if typ.Kind() == reflect.Struct {
		val = val.Addr()
	}
	if hook, ok := val.Interface().(BeforeQueryInterface); ok {
		methods.beforeQueries = append(methods.beforeQueries, hook)
	}
	if hook, ok := val.Interface().(BeforeCreateInterface); ok {
		methods.beforeCreates = append(methods.beforeCreates, hook)
	}
	if hook, ok := val.Interface().(BeforeUpdateInterface); ok {
		methods.beforeUpdates = append(methods.beforeUpdates, hook)
	}
	if hook, ok := val.Interface().(BeforeDeleteInterface); ok {
		methods.beforeDeletes = append(methods.beforeDeletes, hook)
	}
	if hook, ok := val.Interface().(AfterQueryInterface); ok {
		methods.afterQueries = append(methods.afterQueries, hook)
	}
	if hook, ok := val.Interface().(AfterCreateInterface); ok {
		methods.afterCreates = append(methods.afterCreates, hook)
	}
	if hook, ok := val.Interface().(AfterUpdateInterface); ok {
		methods.afterUpdates = append(methods.afterUpdates, hook)
	}
	if hook, ok := val.Interface().(AfterDeleteInterface); ok {
		methods.afterDeletes = append(methods.afterDeletes, hook)
	}
}

func (e *Engine) cleanHooks() {
	e.hookMethods = nil
}

func (e *Engine) setHooks() *Engine {
	e.hookMethods = getHookMethods(e.model)
	return e
}

func (e *Engine) execBeforeQueryHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.beforeQueries {
			if hook == nil {
				continue
			}
			if err = hook.BeforeQueryData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execBeforeCreateHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.beforeCreates {
			if hook == nil {
				continue
			}
			if err = hook.BeforeCreateData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execBeforeUpdateHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.beforeUpdates {
			if hook == nil {
				continue
			}
			if err = hook.BeforeUpdateData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execBeforeDeleteHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.beforeDeletes {
			if hook == nil {
				continue
			}
			if err = hook.BeforeDeleteData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execAfterQueryHooks(rows int64) (err error) {
	if len(e.hookMethods.afterQueries) == 0 {
		e.setHooks()
	}
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.afterQueries {
			if hook == nil {
				continue
			}
			if err = hook.AfterQueryData(e.clone(), rows > 0); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execAfterCreateHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.afterCreates {
			if hook == nil {
				continue
			}
			if err = hook.AfterCreateData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execAfterUpdateHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.afterUpdates {
			if hook == nil {
				continue
			}
			if err = hook.AfterUpdateData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}

func (e *Engine) execAfterDeleteHooks() (err error) {
	if e.hookMethods != nil {
		for _, hook := range e.hookMethods.afterDeletes {
			if hook == nil {
				continue
			}
			if err = hook.AfterDeleteData(e.clone()); err != nil {
				return log.Errorf(err.Error())
			}
		}
	}
	return nil
}
