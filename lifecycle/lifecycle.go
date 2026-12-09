package lifecycle

import "context"

//--------------------------------------------
// 生命周期功能接口
//--------------------------------------------

//Startable 启动
type Startable interface {
    Start(ctx context.Context) error
}

//Closable 关闭,释放资源
type Closable interface {
    Close(ctx context.Context) error
}

//Stoppable 停止
type Stoppable interface {
    Stop(ctx context.Context) error
}

//Enableable 查询是否启用
type Enableable interface {
    IsEnabled() bool
}

// Named 模块名
type Named interface {
    //Name 全局唯一标识
    Name() string
}

// Requirable 可选
type Requirable interface {
    Required() bool
}

//type Switchable interface {
//    Enable() error
//    Disable() error
//}

//--------------------------------------------
// 帮助函数
//--------------------------------------------

func IsStartable(c any) bool {
    _, ok := c.(Startable)
    return ok
}

func IsClosable(c any) bool {
    _, ok := c.(Closable)
    return ok
}

func IsStoppable(c any) bool {
    _, ok := c.(Stoppable)
    return ok
}

func IsEnableable(c any) bool {
    _, ok := c.(Enableable)
    return ok
}

func IsNamed(c any) bool {
    _, ok := c.(Named)
    return ok
}

func GetName(c any) string {
    if named, ok := c.(Named); ok {
        return named.Name()
    }
    return "anonymous"
}

func SafeStart(ctx context.Context, c any) error {
    if s, ok := c.(Startable); ok {
        return s.Start(ctx)
    }
    return nil
}

func SafeClose(ctx context.Context, c any) error {
    if s, ok := c.(Closable); ok {
        return s.Close(ctx)
    }
    return nil
}

func SafeStop(ctx context.Context, c any) error {
    if s, ok := c.(Stoppable); ok {
        return s.Stop(ctx)
    }
    return nil
}

func SafeIsEnabled(c any) bool {
    if s, ok := c.(Enableable); ok {
        return s.IsEnabled()
    }
    return true
}
