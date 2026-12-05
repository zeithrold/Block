package engine

import (
	"context"

	"github.com/zeithrold/block/internal/javaruntime"
)

type (
	JavaRuntime = javaruntime.Runtime
	JavaEntry   = javaruntime.Entry
)

func (e *Engine) ListJava(ctx context.Context) ([]JavaEntry, error) {
	registry, err := javaruntime.Open()
	if err != nil {
		return nil, err
	}
	return registry.List(ctx)
}

func (e *Engine) AddJava(ctx context.Context, name, executable string) (JavaRuntime, error) {
	registry, err := javaruntime.Open()
	if err != nil {
		return JavaRuntime{}, err
	}
	return registry.Add(ctx, name, executable)
}

func (e *Engine) UseJava(ctx context.Context, name string) (JavaRuntime, error) {
	registry, err := javaruntime.Open()
	if err != nil {
		return JavaRuntime{}, err
	}
	return registry.Use(ctx, name)
}

func (e *Engine) RemoveJava(ctx context.Context, name string) error {
	registry, err := javaruntime.Open()
	if err != nil {
		return err
	}
	return registry.Remove(ctx, name)
}
