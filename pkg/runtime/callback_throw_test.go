package runtime

import (
	"testing"

	"github.com/duso-org/duso/pkg/script"
)

// TestCallbackThrowKeepsValue verifies that a value thrown inside a map(),
// filter() or reduce() callback reaches the enclosing catch with its type
// intact, the same as a throw from a for loop or a sort() comparator.
func TestCallbackThrowKeepsValue(t *testing.T) {
	registerOnce.Do(RegisterBuiltins)

	src := `
function check(name, e)
  if type(e.message) != "object" then
    throw(name + ": e.message is " + type(e.message) + ", want object")
  end
  if e.message.code != "STOP" then
    throw(name + ": e.message.code = " + e.message.code + ", want STOP")
  end
end

function boom(x)
  throw({code = "STOP", value = x})
end

try
  map([1, 2], boom)
  throw("map: no error raised")
catch (e)
  check("map", e)
end

try
  filter([1, 2], boom)
  throw("filter: no error raised")
catch (e)
  check("filter", e)
end

try
  reduce([1, 2], function(acc, x) return boom(x) end, 0)
  throw("reduce: no error raised")
catch (e)
  check("reduce", e)
end

try
  map([1], function(x) throw("plain text") end)
catch (e)
  if e.message != "plain text" then
    throw("map string throw: e.message = " + e.message + ", want plain text")
  end
end
`
	interp := script.NewInterpreter()
	if _, err := interp.Execute(src); err != nil {
		t.Fatalf("callback throw script failed: %v", err)
	}
}
