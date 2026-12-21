package filtrx

import (
	"errors"
	"net/url"
	"strconv"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestErrorKinds(t *testing.T) {
	Convey("Given inputs that each fail in one layer", t, func() {
		Convey("When Where gets a value that is not a struct", func() {
			_, err := Where(42)
			Convey("Then the error matches ErrCompile and only ErrCompile", func() {
				So(errors.Is(err, ErrCompile), ShouldBeTrue)
				So(errors.Is(err, ErrBind), ShouldBeFalse)
				So(err.Error(), ShouldEqual, "filtrx: Where requires a struct, got int")
			})
		})
		Convey("When Bind gets a value that does not parse as its field's type", func() {
			var f struct {
				Age Opt[int] `filtrx:"age"`
			}
			err := Bind(url.Values{"age": {"x"}}, &f)
			Convey("Then the error matches ErrBind and unwraps to the parse error", func() {
				So(errors.Is(err, ErrBind), ShouldBeTrue)
				So(errors.Is(err, ErrCompile), ShouldBeFalse)
				var numErr *strconv.NumError
				So(errors.As(err, &numErr), ShouldBeTrue)
				So(err.Error(), ShouldStartWith, `filtrx: bind "age": `)
			})
		})
		Convey("When BindPage gets a page size that is not an integer", func() {
			_, err := BindPage(url.Values{"first": {"ten"}})
			Convey("Then the error matches ErrBind and keeps its message", func() {
				So(errors.Is(err, ErrBind), ShouldBeTrue)
				So(err.Error(), ShouldStartWith, `filtrx: bind page "first": `)
			})
		})
		Convey("When Bind gets a destination that is not a pointer", func() {
			err := Bind(url.Values{}, struct{}{})
			Convey("Then the error matches ErrBind", func() {
				So(errors.Is(err, ErrBind), ShouldBeTrue)
			})
		})
		Convey("When a cursor is not valid base64", func() {
			_, err := decodeCursor("!!!")
			Convey("Then the error matches ErrCursor and not ErrCompile", func() {
				So(errors.Is(err, ErrCursor), ShouldBeTrue)
				So(errors.Is(err, ErrCompile), ShouldBeFalse)
			})
		})
		Convey("When a cursor element has an unknown type tag", func() {
			_, err := fromCursorElem(cursorElem{T: "?"})
			Convey("Then the error matches ErrCursor", func() {
				So(errors.Is(err, ErrCursor), ShouldBeTrue)
			})
		})
		Convey("When Opt.Scan gets a value of the wrong type", func() {
			var o Opt[int]
			err := o.Scan("text")
			Convey("Then the error matches ErrQuery", func() {
				So(errors.Is(err, ErrQuery), ShouldBeTrue)
			})
		})
		Convey("When a keyset value has a type that a cursor cannot carry", func() {
			_, err := toCursorElem(struct{}{})
			Convey("Then the error matches ErrCompile", func() {
				So(errors.Is(err, ErrCompile), ShouldBeTrue)
			})
		})
	})
}
