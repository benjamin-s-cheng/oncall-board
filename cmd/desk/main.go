package main

import "bench/oncall/internal/desk"

func main() {
    desk.Listen(":8740")
}
