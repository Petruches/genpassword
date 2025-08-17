package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
	"unicode"
)

var arr_lettars []string = []string{
	"A", "a", "B", "b", "C", "c", "D", "d", "E", "e", "F", "f", "G", "g", "H", "h",
	"I", "i", "J", "j", "K", "k", "L", "l", "M", "m", "N", "n", "O", "o", "P", "p",
	"Q", "q", "R", "r", "S", "s", "T", "t", "U", "u", "V", "v", "W", "w", "X", "x",
	"Y", "y", "Z", "z"}

var arr_symbol []string = []string{"/", ")", "(", "*", "&", "?", "^", "%", "$", "#", "@", "!", "|", "]", "[", "}", "{", "+", "-", "<", ">"}

var arr_num []string = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}

var passwd1 string = ""
var passwd2 string = ""
var passwd3 string = ""

func RandInt(min, max int) int {
	return min + rand.Intn(max-min)
}

func CheckArg() {
	if len(os.Args) < 2 {
		fmt.Println("null")
		os.Exit(1)
	}
	str := os.Args[1]
	for _, sym := range str {
		if !unicode.IsNumber(sym) {
			fmt.Println("oshibka, nyjna cifra")
			os.Exit(1)
		}
	}
}

func GenPassword(pass *string) {
	CheckArg()
	r, _ := strconv.Atoi(os.Args[1]) //convert at number
	for i := 0; i < r; i++ {
		res_arr := RandInt(1, 4)
		if res_arr == 1 {
			res := RandInt(0, len(arr_lettars)-1)
			*pass += arr_lettars[res]
		} else if res_arr == 2 {
			res := RandInt(0, len(arr_symbol)-1)
			*pass += arr_symbol[res]
		} else {
			res := RandInt(0, len(arr_num)-1)
			*pass += arr_num[res]
		}
	}
}

func main() {

	go GenPassword(&passwd1)
	go GenPassword(&passwd2)
	go GenPassword(&passwd3)
	time.Sleep(time.Second)
	fmt.Println(passwd1)
	fmt.Println(passwd2)
	fmt.Println(passwd3)
}
