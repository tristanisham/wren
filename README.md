# Wren for Go

[Wren](https://wren.io/) is a small scripting language you can embed in your Go
programs. Say you're writing a game and want to change how many points a player
earns for a win. You can put that rule in a Wren script, call it from Go, and
change the script without rebuilding your game.

This is a pure Go implementation of Wren 0.4.0. The compiler, virtual machine,
and core library ship with your program. All you need is Go 1.27 or newer.
There are no third-party dependencies, C libraries, or build flags.

## Installing Wren

From the directory containing your project's `go.mod`, run

```sh
go get github.com/tristanisham/wren@master
```

Go records the revision it downloads in your `go.mod`. Use `@master` because
the older tags and the `main` branch contain the original C implementation.

## Calling Wren from Go

Save this as `main.go` and run `go run .` to try it out.

```go
package main

import (
	"fmt"
	"log"

	"github.com/tristanisham/wren"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	vm := wren.New()
	defer vm.Close()

	err := vm.Interpret("game", `
class Score {
  static win(points, streak) { points + 100 * streak }
}
`)
	if err != nil {
		return err
	}

	score, err := vm.Lookup("game", "Score")
	if err != nil {
		return err
	}
	defer score.Release()

	points, err := score.CallNumber[int]("win(_,_)", 500, 3)
	if err != nil {
		return err
	}
	fmt.Println(points) // 800
	return nil
}
```

`Interpret` compiles and runs the script. The first argument names the module.
You can call it whatever you like as long as you use the same name in `Lookup`.

`Lookup` gives you a handle to the `Score` class. Keep that handle around and
call it each time a player wins. You only need to load the script once.

Wren uses the method name and the number of arguments to decide which method
to call. Each `_` stands for one argument.

| Wren | Go |
| --- | --- |
| `Score.win(500, 3)` | `score.Call("win(_,_)", 500, 3)` |
| `player.reset()` | `player.Call("reset()")` |
| `player.name` | `player.Call("name")` |
| `player.name = "Ada"` | `player.Call("name=(_)", "Ada")` |

`Call` returns `(any, error)`. Wren numbers come back as `float64`.
`CallNumber[int]` checks that the answer fits in an `int` without rounding.
Strings and booleans come back as Go strings and booleans, and `null` becomes
`nil`. Lists and maps are copied into `[]any` and `map[any]any`. Use
`vm.Slots()` if you need to work with a large collection in place.

## Loading scripts from disk

Move the `Score` class into `scripts/score.wren`. Add `"os"` to the imports
and replace the start of `run` through the call to `Interpret` with

```go
vm := wren.New(wren.WithModules(os.DirFS("scripts")))
defer vm.Close()

err := vm.Interpret("game", `import "score" for Score`)
```

The rest of the example stays the same. Wren loads `score.wren` on the first
import. Restart the program after editing the file to pick up your changes.
`WithModules` accepts any `fs.FS`, including an `embed.FS` if you want to
bundle your scripts in the executable.

## Calling Go from Wren

Sometimes the script needs information your program already has. Here's how
to let Wren ask Go for the current player's name. Replace `run` in the first
example with this function.

```go
func run() error {
	vm := wren.New()
	defer vm.Close()

	player := "Ada"
	err := vm.Define("game", "Game", wren.Class{
		Methods: map[string]wren.Func{
			"static player": func(args []any) (any, error) {
				return player, nil
			},
		},
	})
	if err != nil {
		return err
	}

	return vm.Interpret("game", `
class Game {
  foreign static player
}
System.print("Welcome, %(Game.player)!") // Welcome, Ada!
`)
}
```

Remove the unused `"fmt"` import. Register the Go function with `Define`
before you load the script. Wren looks up the function when it runs the class
declaration. `args[0]` is the receiver and `args[1:]` holds the arguments.

`System.print` writes to standard output. Pass `wren.WithOutput(w)` to
`wren.New` to send output to any `io.Writer`.

## Running scripts in your application

- Use one VM per goroutine if you're running scripts in parallel. A callback
  can't call back into the same VM while it's running.
- Use `InterpretContext` or `CallContext` to put a deadline on a script.
  A Go callback that blocks must handle its own cancellation.
- Use `errors.As` to get a `*wren.CompileError` with diagnostics or a
  `*wren.RuntimeError` with the Wren stack trace.

See the [Go examples](example_test.go) for foreign objects, imports and error
handling. The [Wren language guide](https://wren.io/syntax.html) covers the
syntax. [GO.md](GO.md) has the implementation notes, tests and benchmarks.
