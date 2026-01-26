package main

func main() {
	bufer := make([]int, 1_000_000_000)
	for true {
		bufer = append(bufer, 1)
	}
}
