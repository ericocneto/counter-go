package main

import (
	"strconv"
	"syscall/js"
)

var (
	count     int
	countText js.Value
	clickHandler js.Func
)

func main() {
	document := js.Global().Get("document")
	countText = document.Call("getElementById", "count")
	button := document.Call("getElementById", "increment")

	setCount(0)

	clickHandler = js.FuncOf(func(this js.Value, args []js.Value) any {
		setCount(count + 1)
		return nil
	})
	button.Call("addEventListener", "click", clickHandler)

	select {}
}

func setCount(value int) {
	count = value
	countText.Set("textContent", "counts: "+strconv.Itoa(count))
}
