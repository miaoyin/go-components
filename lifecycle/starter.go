package lifecycle

import (
    "context"
    "sync"
    "time"
)

type Logger interface{
    Info(msg string, keysAndValues ...interface{})
    Warn(msg string, keysAndValues ...interface{})
    Error(msg string, keysAndValues ...interface{})
}

//ComponentProvider 组件提供者
type ComponentProvider interface {
    List() []any
}

type StarterOption func(*Starter)

//Starter 启动过程
type Starter struct{
    logger        Logger
    compProvider  ComponentProvider

    mu            sync.Mutex
    // 可选配置
    startTimeout  time.Duration
    closeTimeout  time.Duration
}

func NewStarter(log Logger, compProvider ComponentProvider, opts ...StarterOption) *Starter {
    s := &Starter{
        logger:   log,
        compProvider: compProvider,
        startTimeout: 30 * time.Second,
        closeTimeout:  10 * time.Second,
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

func WithStartTimeout(d time.Duration) StarterOption {
    return func(s *Starter) { s.startTimeout = d }
}

func WithCloseTimeout(d time.Duration) StarterOption {
    return func(s *Starter) { s.closeTimeout = d }
}

func (s *Starter) Run(ctx context.Context) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    components := s.compProvider.List()

    s.logger.Info("starter begin run, component count", "count", len(components))

    for compIdx, comp := range components {
        if !IsStartable(comp) {
            continue
        }
        compName := GetName(comp)
        if !SafeIsEnabled(comp){
            s.logger.Info("component disable, skip",
                "index", compIdx, "name", compName)
            continue
        }
        runCtx, cancel := context.WithTimeout(ctx, s.startTimeout)
        err := SafeStart(runCtx, comp)
        cancel()
        if err != nil {
            s.logger.Error("component start failed, begin rollback stop",
                "index", compIdx, "name", compName, "error", err)
            shutdownCtx, cancelRollback := context.WithTimeout(context.Background(), s.closeTimeout)
            _ = s.stopRange(shutdownCtx, compIdx-1)
            cancelRollback()
            return err
        }
        s.logger.Info("component start success", "index", compIdx, "name", compName)
    }
    s.logger.Info("starter all components started")
    return nil
}

func (s *Starter) Shutdown(ctx context.Context) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    components := s.compProvider.List()
    startedCount := len(components)
    s.logger.Info("starter begin shutdown", "startedCount", startedCount)
    err := s.stopRange(ctx, startedCount-1)
    if err != nil {
        s.logger.Error("starter shutdown partial error", "error", err)
    }else{
        s.logger.Info("starter shutdown complete")
    }
    return err
}

func (s *Starter) stopRange(ctx context.Context, upTo int) error {
    var firstErr error
    components := s.compProvider.List()
    for i := upTo; i >= 0; i-- {
        idx := i
        comp := components[idx]
        if !IsClosable(comp) {
            continue
        }
        compName := GetName(comp)
        closeCtx, cancel := context.WithTimeout(ctx, s.closeTimeout)
        err := SafeClose(closeCtx, comp)
        cancel()
        if err != nil {
            s.logger.Error("component stop failed", "index", idx, "name", compName, "error", err)
            if firstErr == nil{
                firstErr = err
            }
        }else{
            s.logger.Info("component stop success", "index", idx, "name", compName)
        }
    }
    return firstErr
}
