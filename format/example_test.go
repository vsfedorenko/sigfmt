package format_test

import (
	"fmt"
	"log"

	"github.com/vsfedorenko/sigfmt/format"
)

func ExampleSource() {
	src := []byte(`package demo

func Serve(
	addr string,
	handler Handler,
) error {
	return nil
}

type Store interface {
	Find(ctx context.Context, firstID string, secondID string, limit int) ([]string, error)
}
`)

	opts := format.DefaultOptions()
	opts.MaxLineLen = 60
	out, err := format.Source(src, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s", out)
	// Output:
	// package demo
	//
	// func Serve(addr string, handler Handler) error {
	// 	return nil
	// }
	//
	// type Store interface {
	// 	Find(ctx context.Context, firstID string,
	// 		secondID string,
	// 		limit int) ([]string, error)
	// }
}

func ExampleOptions_paramGroups() {
	src := []byte(`package demo

func Exec(ctx context.Context, tx *sql.Tx, query string, args []any, verbose bool) error {
	return nil
}
`)

	opts := format.DefaultOptions()
	opts.MaxLineLen = 60
	opts.ParamGroups = [][]string{{"context.Context", "*sql.Tx"}}
	out, err := format.Source(src, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s", out)
	// Output:
	// package demo
	//
	// func Exec(ctx context.Context, tx *sql.Tx,
	// 	query string, args []any, verbose bool) error {
	// 	return nil
	// }
}
