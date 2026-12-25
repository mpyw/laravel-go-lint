// Package remembered holds the cases of the session values that are read as a type.
package remembered

import (
	"fmt"
	"time"

	"go.laravel.com/numeric"
	"go.laravel.com/session"
)

// These are types of the application.
type (
	Role string
	Cart struct {
		Items []Item `json:"items"`
	}
	Item struct {
		Name  string
		Count int
		Role  Role
		Price numeric.Decimal
	}
	Tree struct{ Trees []Tree }
	Lost struct {
		Name  string
		count int
	}
	Hidden struct{ count int }
	Grid   struct{ Cells map[int]string }
	Kept   struct {
		Name   string
		Secret string `json:"-"`
	}
	Pair struct{ Cart }
	Late struct{ Wait time.Duration }
	Slug struct{ text string }
)

// MarshalText writes the slug. Nothing reads it back.
func (s Slug) MarshalText() ([]byte, error) { return []byte(s.text), nil }

// Admin is a role.
const Admin Role = "admin"

// key is where each case puts its value.
const key = "v"

func where() string { return key }

type s = *session.Session

// A Case puts a value in a session, or not, and reads it back as its type.
type Case struct {
	Put  any
	Read func(s s) (held bool)
}

func ok[T any](_ T, ok bool) bool { return ok }

// Reads hold for what was put, but for those with a report.
var Reads = []Case{
	{int64(7), func(s s) bool {
		_, held := s.Get("v").(int64) // want `^this assertion never holds, since a session keeps its values as JSON, and gives back no int64, but a float64: read it with s\.Value\[int64\]\("v"\)$`
		return held
	}},
	{7, func(s s) bool {
		id, _ := s.Get("v").(int) // want `gives back no int, but a float64: read it with s\.Value\[int\]\("v"\)$`
		return id == 7
	}},
	{Admin, func(s s) bool {
		_, held := s.Get("v").(Role) // want `gives back no Role, but a string: read it with s\.Value\[Role\]\("v"\)$`
		return held
	}},
	{[]string{"a"}, func(s s) bool {
		_, held := s.Get("v").([]string) // want `gives back no \[\]string, but an \[\]any: read it with s\.Value\[\[\]string\]\("v"\)$`
		return held
	}},
	{map[string]string{"a": "b"}, func(s s) bool {
		_, held := s.Get("v").(map[string]string) // want `gives back no map\[string\]string, but a map\[string\]any: read it with s\.Value\[map\[string\]string\]\("v"\)$`
		return held
	}},
	{map[int]any{1: "b"}, func(s s) bool {
		_, held := s.Get("v").(map[int]any) // want `gives back no map\[int\]any, but a map\[string\]any$`
		return held
	}},
	{Slug{"a"}, func(s s) bool {
		_, held := s.Get("v").(Slug) // want `gives back no Slug$`
		return held
	}},
	{map[int]string{1: "b"}, func(s s) bool {
		_, held := s.Get("v").(map[int]string) // want `gives back no map\[int\]string, but a map\[string\]any$`
		return held
	}},
	{Cart{[]Item{{"a", 1, Admin, numeric.FromInt(1)}}}, func(s s) bool {
		_, held := s.Get("v").(Cart) // want `gives back no Cart, but a map\[string\]any: read it with s\.Value\[Cart\]\("v"\)$`
		return held
	}},
	{Tree{[]Tree{{}}}, func(s s) bool {
		_, held := s.Get("v").(Tree) // want `: read it with s\.Value\[Tree\]\("v"\)$`
		return held
	}},
	{&Cart{}, func(s s) bool {
		_, held := s.Get("v").(*Cart) // want `gives back no \*Cart$`
		return held
	}},
	// Value can't give these back as they were.
	{Lost{"a", 1}, func(s s) bool {
		_, held := s.Get("v").(Lost) // want `gives back no Lost, but a map\[string\]any$`
		return held
	}},
	{Grid{map[int]string{1: "a"}}, func(s s) bool {
		_, held := s.Get("v").(Grid) // want `gives back no Grid, but a map\[string\]any$`
		return held
	}},
	{[]time.Duration{}, func(s s) bool {
		_, held := s.Get("v").([]time.Duration) // want `gives back no \[\]time\.Duration, but an \[\]any$`
		return held
	}},
	{Kept{"a", "b"}, func(s s) bool {
		_, held := s.Get("v").(Kept) // want `gives back no Kept, but a map\[string\]any$`
		return held
	}},
	{Pair{Cart{}}, func(s s) bool {
		_, held := s.Get("v").(Pair) // want `gives back no Pair, but a map\[string\]any$`
		return held
	}},
	{true, func(s s) bool {
		type yes bool
		_, held := s.Get("v").(yes) // want `gives back no yes, but a bool: read it with s\.Value\[yes\]\("v"\)$`
		return held
	}},
	{[]byte("a"), func(s s) bool {
		_, held := s.Get("v").([]byte) // want `gives back no \[\]byte: read it with s\.Value\[\[\]byte\]\("v"\)$`
		return held
	}},
	{time.Now(), func(s s) bool {
		_, held := s.Get("v").(time.Time) // want `gives back no time\.Time: read it with s\.Value\[time\.Time\]\("v"\)$`
		return held
	}},
	{numeric.FromInt(1), func(s s) bool {
		_, held := s.Get("v").(numeric.Decimal) // want `gives back no numeric\.Decimal: read it with s\.Value\[numeric\.Decimal\]\("v"\)$`
		return held
	}},

	// A comparison holds only for the same type.
	{2, func(s s) bool {
		return s.Get("v") == 2 // want `^this comparison is always false, since a session keeps its values as JSON, and gives back no int, but a float64: read it with s\.Value\[int\]\("v"\)$`
	}},
	{2, func(s s) bool {
		return !(2 != (s.Get("v"))) // want `^this comparison is always true, .* no int, but a float64: read it with s\.Value\[int\]\("v"\)$`
	}},
	{Admin, func(s s) bool {
		return s.Get("v") == Admin // want `^this comparison is always false, .* no Role, but a string: read it with s\.Value\[Role\]\("v"\)$`
	}},

	// A variable that starts with the value.
	{7, func(s s) bool {
		value := s.Get("v")
		if value == nil {
			return false
		}
		id, _ := value.(int) // want `^this assertion never holds, .*: read it with s\.Value\[int\]\("v"\)$`

		return id == 7
	}},
	{7, func(s s) bool {
		s.FlashInput(map[string]any{"count": 7})
		old, _ := s.OldInput("count")
		_, held := old.(int) // want `^this assertion never holds, .* no int, but a float64$`

		return held
	}},

	// Forms that hardly anyone writes.
	{7, func(s s) bool {
		_, held := (*session.Session).Get(s, "v").(int) // want `gives back no int, but a float64$`
		return held
	}},
	{7, func(s s) bool {
		_, held := s.Get(where()).(int) // want `: read it with s\.Value\[int\]\(where\(\)\)$`
		return held
	}},
	{Cart{}, func(s s) bool {
		_, held := s.Get(key).(Cart) // want `: read it with s\.Value\[Cart\]\(key\)$`
		return held
	}},
	{nil, func(s s) bool {
		return s.Get("v") == s // want `^this comparison is always false, .* gives back no s$`
	}},

	// The fixes, and the types that JSON has.
	{int64(7), func(s s) bool { return ok(s.Value[int64]("v")) }},
	{Admin, func(s s) bool { return ok(s.Value[Role]("v")) }},
	{[]string{"a"}, func(s s) bool { return ok(s.Value[[]string]("v")) }},
	{map[string]string{"a": "b"}, func(s s) bool { return ok(s.Value[map[string]string]("v")) }},
	{Cart{[]Item{{"a", 1, Admin, numeric.FromInt(1)}}}, func(s s) bool {
		cart, held := s.Value[Cart]("v")
		return held && cart.Items[0].Count == 1 && cart.Items[0].Price.Equal(numeric.FromInt(1))
	}},
	{Tree{[]Tree{{}}}, func(s s) bool {
		tree, held := s.Value[Tree]("v")
		return held && len(tree.Trees) == 1
	}},
	{[]byte("a"), func(s s) bool {
		text, _ := s.Value[[]byte]("v")
		return string(text) == "a"
	}},
	{time.Now(), func(s s) bool { return ok(s.Value[time.Time]("v")) }},
	{numeric.FromInt(1), func(s s) bool { return ok(s.Value[numeric.Decimal]("v")) }},
	{7, func(s s) bool { return s.Get("v").(float64) == 7 }},
	{7, func(s s) bool { return s.Get("v") == 7.0 }},
	{"a", func(s s) bool { return s.Get("v").(string) == "a" && s.Get("v") == "a" }},
	{true, func(s s) bool { return s.Get("v").(bool) && s.Get("v") == true }},
	{[]string{"a"}, func(s s) bool { return len(s.Get("v").([]any)) == 1 }},
	{Cart{}, func(s s) bool { return s.Get("v").(map[string]any) != nil && s.Get("v") != nil }},
	{7, func(s s) bool { return s.Get("v").(any) != nil && s.Get("v").(comparable2) != nil }},

	// A type switch, or several assertions, name the types that may be there.
	{7, func(s s) bool {
		switch s.Get("v").(type) {
		case int, float64:
			return true
		}
		return false
	}},
	{7, func(s s) bool {
		value := s.Get("v")
		if _, held := value.(int); held {
			return true
		}
		_, held := value.(float64)

		return held
	}},
	{7, func(s s) bool {
		value := s.Get("v")
		value = 7
		_, held := value.(int)

		return held
	}},
	{7, func(s s) bool { return as[float64](s) }},
	{[]int{1}, func(s s) bool { return lists[any](s) }},
	{map[string]int{"a": 1}, func(s s) bool { return maps[string, any](s) }},
	{nil, func(s s) bool {
		var none fmt.Stringer
		return s.Get("v") == none
	}},
	{7, func(s s) bool { return s.Get("v") == s.Get("v") }},
}

// Refused are values that Put panics on, so a session never holds one.
var Refused = []Case{
	{Hidden{1}, func(s s) bool {
		_, held := s.Get("v").(Hidden) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each Hidden$`
		return held
	}},
	{Late{1}, func(s s) bool {
		_, held := s.Get("v").(Late) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each Late$`
		return held
	}},
	{complex64(1), func(s s) bool {
		_, held := s.Get("v").(complex64) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each complex64$`
		return held
	}},
	{time.Second, func(s s) bool {
		_, held := s.Get("v").(time.Duration) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each time\.Duration$`
		return held
	}},
	{make(chan int), func(s s) bool {
		_, held := s.Get("v").(chan int) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each chan int$`
		return held
	}},
	{func() {}, func(s s) bool {
		_, held := s.Get("v").(func()) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each func\(\)$`
		return held
	}},
	{(func())(nil), func(s s) bool {
		_, held := s.Get("v").(func()) // want `^this assertion never holds, since a session keeps its values as JSON, and Put panics on each func\(\)$`
		return held
	}},
}

// comparable2 is an interface that any value has.
type comparable2 interface{}

func as[T any](s s) bool {
	_, held := s.Get("v").(T)

	return held
}

func lists[T any](s s) bool {
	_, held := s.Get("v").([]T)

	return held
}

func maps[K comparable, T any](s s) bool {
	_, held := s.Get("v").(map[K]T)

	return held
}

// A Store isn't a session.
type Store struct{}

// Get gives what was put.
func (Store) Get(string) any { return 7 }

// unsure has reads that aren't followed.
func unsure(s s, store Store, read func(string) any, value any) {
	var id any = s.Get("id")
	_, _ = id.(int)
	_, _ = s.All()["id"].(int)
	_, _ = store.Get("id").(int)
	_, _ = read("id").(int)
	_, _ = value.(int)
	_, _ = s.Get("id").(fmt.Stringer)
	_ = s.Get
	one, two := s.Get("one"), s.Get("two")
	_, _ = one.(int)
	_, _ = two.(int)
	var box struct{ value any }
	box.value = s.Get("id")
	_, _ = box.value.(int)
	switch s.Get("step") {
	case 1:
	}
}

var _ = unsure
