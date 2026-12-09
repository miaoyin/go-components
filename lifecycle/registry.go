package lifecycle

import "sync"

var _ ComponentProvider = (*Registry)(nil)

//Registry 仅仅提供注册和列表
// 具体能力通过断言获取
type Registry struct {
    components []any
    mu         sync.RWMutex
}

func NewRegistry() *Registry {
    return &Registry{}
}

// Register 统一注册入口
//  不提供name, 通过断言获取
func (r *Registry) Register(c any) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.components = append(r.components, c)
}

//List 返回列表快照
func (r *Registry) List() []any {
    r.mu.RLock()
    defer r.mu.RUnlock()
    out := make([]any, len(r.components))
    copy(out, r.components)
    return out
}


//-------------------------------------
//  工具函数
//-------------------------------------

func FindByName(r *Registry, name string) (any, bool) {
    for _, c := range r.List() {
        if named, ok := c.(Named); ok && named.Name() == name {
            return c, true
        }
    }
    return nil, false
}

//FilterByType 根据类型查找
func FilterByType[T any](r *Registry) []T {
    var res []T
    for _, c := range r.List() {
        if v, ok := c.(T); ok {
            res = append(res, v)
        }
    }
    return res
}
