package srlog

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"github.com/ansel1/merry/v2"
	"github.com/bobg/go-generics/v4/slices"
	prettyconsole "github.com/thessem/zap-prettyconsole"
	"io/fs"
	"log/slog"
)

func errorAttrs(err error) slog.Attr {
	const (
		stack   = "stack"
		message = "message"
	)

	m := merry.Values(err)
	attrs := make([]slog.Attr, 0, 1+len(m))

	attrs = append(attrs, slog.String(message, err.Error()))
	for k, v := range m {
		ks := fmt.Sprint(k)
		if ks == stack {
			v = prettyconsole.FormattedStringValue(merry.Stacktrace(err))
		}
		attrs = append(attrs, slog.Any(ks, v))
	}

	slices.SortFunc(attrs, func(a, b slog.Attr) int {
		if a.Key == message {
			return -1
		}
		if b.Key == message {
			return 1
		}
		if a.Key == stack {
			return 1
		}
		if b.Key == stack {
			return -1
		}
		return cmp.Compare(a.Key, b.Key)
	})

	return slog.GroupAttrs("error", attrs...)
}

func deferWrap(_ context.Context, err *error) {
	if err == nil {
		return
	}

	if errors.Is(*err, fs.SkipDir) || errors.Is(*err, fs.SkipAll) {
		// go standard library doesn't properly handle these being wrapped
		return
	}

	*err = merry.WrapSkipping(*err, 1)
}
