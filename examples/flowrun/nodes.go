package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/mind-vm/flowit/go/engine"
)

// ErrDivideByZero is the error of the node "Divide" when its divisor is 0.
var ErrDivideByZero = errors.New("division by zero")

// NodeTypes are the engine node types of the app, by the op of the node (BlueprintData.Op). Inputs come by
// handle ID: the inline value of an unconnected pin (data.values) or the value of the incoming edge. JSON
// numbers are float64. slow is how long "wait" takes; it stops early when the run is stopped.
func NodeTypes(slow time.Duration) engine.NodeTypes {
	return engine.NodeTypes{
		opNumber: func(_ engine.Ctx, in engine.Values) (engine.Values, error) {
			v, err := number(in, "value")
			return engine.Values{"out": v}, err
		},
		opAdd: binary(func(a, b float64) (float64, error) { return a + b, nil }),
		opMultiply: binary(func(a, b float64) (float64, error) {
			return a * b, nil
		}),
		opDivide: binary(func(a, b float64) (float64, error) {
			if b == 0 {
				return 0, ErrDivideByZero
			}
			return a / b, nil
		}),
		opWait: func(ctx engine.Ctx, in engine.Values) (engine.Values, error) {
			v, err := number(in, "value")
			if err != nil {
				return nil, err
			}
			const steps = 4
			for i := range steps {
				ctx.Progress(float64(i) / steps)
				select {
				case <-ctx.Context().Done():
					return nil, ctx.Context().Err()
				case <-time.After(slow / steps):
				}
			}
			return engine.Values{"out": v}, nil
		},
		opResult: func(_ engine.Ctx, in engine.Values) (engine.Values, error) {
			v, err := number(in, "value")
			return engine.Values{"result": v}, err
		},
	}
}

// binary is a node with the inputs a and b and the output out.
func binary(f func(a, b float64) (float64, error)) engine.NodeType {
	return func(_ engine.Ctx, in engine.Values) (engine.Values, error) {
		a, err := number(in, "a")
		if err != nil {
			return nil, err
		}
		b, err := number(in, "b")
		if err != nil {
			return nil, err
		}
		v, err := f(a, b)
		if err != nil {
			return nil, err
		}
		return engine.Values{"out": v}, nil
	}
}

// number reads input k as a number; an inline field may still hold text.
func number(in engine.Values, k string) (float64, error) {
	switch v := in[k].(type) {
	case float64:
		return v, nil
	case nil:
		return 0, fmt.Errorf("input %q has no value", k)
	case string:
		var f float64
		if _, err := fmt.Sscan(v, &f); err != nil {
			return 0, fmt.Errorf("input %q is not a number: %q", k, v)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("input %q is not a number", k)
	}
}
