<!--
title: Mergo
summary: Merge Go structs and maps, choose options, and migrate to dario.cat/mergo.
language: en
feed: false
-->
# Mergo

Mergo fills empty destination values from a source of the same type. It is useful for layering configuration defaults over values an application already has. It mutates the destination; it is not a general deep-copy or validation library.

These guides target **v1.1.0** and Go 1.18 or later. Mergo v1 is in maintenance mode. Bug fixes, compatibility improvements and narrowly scoped opt-in safeguards may be included in v1 releases. New merge semantics and broader API changes are reserved for v2.

## Install

Use the pinned command after the tag is published. Until then, use the [latest published release](https://github.com/darccio/mergo/releases/latest) for production.

```sh
go get dario.cat/mergo@v1.1.0
```

Import `dario.cat/mergo`, without a `/v1` suffix. Existing users of `github.com/imdario/mergo` should read the [migration guide](migration.md) before updating.

## Fill defaults, then override

Pass a pointer to the destination and a source of the same type to `mergo.Merge`. A pointer to that source type also works. By default, non-empty destination values win. `WithOverride` gives non-empty source values priority for ordinary scalar struct fields.

This runnable example imports `fmt` and `dario.cat/mergo`:

```go
func ExampleMerge_defaults() {
	type Config struct {
		Host string
		Port int
	}
	src := Config{Host: "default.example", Port: 8080}
	dst := Config{Host: "custom.example"}
	if err := mergo.Merge(&dst, src); err != nil {
		panic(err)
	}
	fmt.Println(dst)
	if err := mergo.Merge(&dst, src, mergo.WithOverride); err != nil {
		panic(err)
	}
	fmt.Println(dst)
	// Output:
	// {custom.example 8080}
	// {default.example 8080}
}
```

An empty scalar is `false`, a numeric zero, or an empty string. Maps and slices with length zero count as empty, and pointers normally inherit the emptiness of their targets. This cannot distinguish an omitted `false` or `0` from one explicitly configured by the caller. See [pointer defaults and empty values](options.md).

## Guides

- [Options](options.md): all eight options, precedence, empty slices, pointer behavior, and map caveats.
- [Transformers](transformers.md): merge `time.Time` using `IsZero`, choose an overwrite policy, and return validation errors.
- [Migration](migration.md): move direct imports to `dario.cat/mergo`, or temporarily pin an indirect legacy dependency.
- [FAQ](faq.md): map values, aliases, JSON numbers, errors, and other boundaries.

## Merge and Map

`Merge` accepts same-type structs, maps, and slices. It recursively visits exported struct fields and maps, subject to the [limitations in the FAQ](faq.md). By default, `Merge` retains destination-only keys.

`Map` maps between a struct and `map[string]interface{}`. It changes the first letter of a key to match a field, or lowercases the first letter of a field to make a map key. It does not interpret JSON tags or convert number types. In the map-to-struct direction, a partial update can delete keys in a map field even without options. Use [WithPreserveMissingMapKeys](options.md#preserving-missing-map-keys) to retain them. [The mapping example and boundaries](faq.md#can-map-convert-json-numbers-or-use-json-tags) show both directions.

Use `Merge(..., WithOverride)` or `Map(..., WithOverride)` in new code. `MergeWithOverwrite` and `MapWithOverwrite` are deprecated convenience wrappers.

## Executable examples and sources

The Go code blocks are examples from [docs_example_test.go](https://github.com/darccio/mergo/blob/master/docs_example_test.go). Put them in a `_test.go` file with `package mergo_test` and the imports noted above each example, or run the repository examples:

```sh
go test ./... -run '^Example' -count=1
```

See the [merge implementation](https://github.com/darccio/mergo/blob/1eff5a7e6fde4c66eed766051d81d8a64678fe7f/merge.go) and [emptiness rules](https://github.com/darccio/mergo/blob/1eff5a7e6fde4c66eed766051d81d8a64678fe7f/mergo.go). Code examples use deterministic output instead of the current time or map iteration order.

## Project links

- [API reference](https://pkg.go.dev/dario.cat/mergo)
- [Source repository](https://github.com/darccio/mergo)
- [Releases](https://github.com/darccio/mergo/releases)
- [Report a bug](https://github.com/darccio/mergo/issues)
- [Sponsor maintenance](https://github.com/sponsors/darccio)

## License

Mergo and these docs are distributed under the [BSD 3-Clause license](LICENSE.txt).
