package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// [[1 2 3] * [1 2 2]]

type Node struct {
	Val  any
	Next *Node
}

func convert(a []any) *Node {
	var b *Node

	for i := len(a) - 1; i >= 0; i-- {
		switch v := a[i].(type) {
		case int, string:
			b = &Node{
				Val:  a[i],
				Next: b,
			}
		case []any:
			b = &Node{
				Val:  convert(v),
				Next: b,
			}
		}
	}
	return b
}

func print_list(head *Node) {
	for head != nil {
		print_value(head.Val)
		if head.Next != nil {
			fmt.Print(" ")
		}
		head = head.Next
	}
}

func print_array(a []any) {
	for i := 0; i < len(a); i++ {
		print_value(a[i])
		if i != len(a)-1 {
			fmt.Print(" ")
		}
	}
}

func print_value(value any) {
	switch v := value.(type) {
	case int, string:
		fmt.Print(v)
	case *Node:
		fmt.Print("[")
		print_list(v)
		fmt.Print("]")
	}
}

func take_2_elements(stack []any) (any, any, []any) {
	if len(stack) < 2 {
		fmt.Println("Less than 2 elements on stack")
		os.Exit(1)
	}
	return stack[len(stack)-2], stack[len(stack)-1], stack[:len(stack)-2]
}

func take_1_element(stack []any) (any, []any) {
	if len(stack) < 1 {
		fmt.Println("Less than 1 element on stack")
		os.Exit(1)
	}
	return stack[len(stack)-1], stack[:len(stack)-1]
}

func take_3_elements(stack []any) (any, any, any, []any) {
	if len(stack) < 3 {
		fmt.Println("Less than 3 elements on stack")
		os.Exit(1)
	}
	return stack[len(stack)-3], stack[len(stack)-2], stack[len(stack)-1], stack[:len(stack)-3]
}

func evalPNR(head *Node) []any {
	var stack []any
	var a any
	var b any
	var c any
	var d *Node
	var res any

	step := 1
	for curr := head; curr != nil; curr = curr.Next {
		switch v := curr.Val.(type) {
		case int:
			stack = append(stack, v)
		case *Node:
			stack = append(stack, v)
		case string:
			switch v {
			case "+":
				a, b, stack = take_2_elements(stack)
				res = a.(int) + b.(int)
				stack = append(stack, res)
			case "-":
				a, b, stack = take_2_elements(stack)
				res = a.(int) - b.(int)
				stack = append(stack, res)
			case "*":
				a, b, stack = take_2_elements(stack)
				res = a.(int) * b.(int)
				stack = append(stack, res)
			case "/":
				a, b, stack = take_2_elements(stack)
				if b == 0 {
					fmt.Println("Нельзя делить на 0")
					os.Exit(1)
				}
				res = a.(int) / b.(int)
				stack = append(stack, res)
			case "neg":
				a, stack = take_1_element(stack)
				res = -a.(int)
				stack = append(stack, res)
			case "swap":
				a, b, stack = take_2_elements(stack)
				stack = append(stack, b, a)
			case "first":
				a, stack = take_1_element(stack)
				stack = append(stack, a.(*Node).Val)
			case "rest":
				a, stack = take_1_element(stack)
				stack = append(stack, a.(*Node).Next)
			case "dup":
				a, stack = take_1_element(stack)
				stack = append(stack, a)
				stack = append(stack, a)
			case "rot":
				a, b, c, stack = take_3_elements(stack)
				stack = append(stack, b, c, a)
			case "cons":
				a, b, stack = take_2_elements(stack)
				d = &Node{
					Val:  b,
					Next: a.(*Node),
				}
				stack = append(stack, d)
			}
		}

		fmt.Printf("step %d (element: ", step)
		print_value(curr.Val)
		fmt.Printf(")\n")
		fmt.Print("  stack:    ")
		if len(stack) == 0 {
			fmt.Println("empty")
		} else {
			print_array(stack)
			fmt.Println()
		}

		fmt.Print("  remainder: ")
		if curr.Next == nil {
			fmt.Println("empty")
		} else {
			print_list(curr.Next)
		}
		println()
		step++

	}
	return stack

}

func split(input string) []any {
	var result []any
	start := -1
	for i := 0; i <= len(input); i++ {
		isDelimiter := i == len(input) || input[i] == ' ' || input[i] == '\t' || input[i] == '\n' || input[i] == '\r'
		isBracket := i < len(input) && (input[i] == '[' || input[i] == ']')

		if !isDelimiter && !isBracket && start == -1 {
			start = i
		} else if (isDelimiter || isBracket) && start != -1 {
			token := input[start:i]
			start = -1

			if num, err := strconv.Atoi(token); err == nil {
				result = append(result, num)
			} else {
				result = append(result, token)
			}
		}
		if isBracket {
			result = append(result, string(input[i]))
		}
	}

	return result
}

func groupTokens(tokens []any) []any {
	var stack [][]any
	stack = append(stack, []any{})

	for _, token := range tokens {
		if token == "[" {
			stack = append(stack, []any{})
		} else if token == "]" {
			subarr := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack[len(stack)-1] = append(stack[len(stack)-1], subarr)
		} else {
			stack[len(stack)-1] = append(stack[len(stack)-1], token)
		}

	}
	return stack[0]
}

func isValid(s string) bool {
	stack := []rune{}
	pairs := map[rune]rune{
		']': '[',
		'}': '{',
		')': '(',
	}

	for _, ch := range s {
		openBracket, isClosing := pairs[ch]

		if ch == '(' || ch == '{' || ch == '[' {
			stack = append(stack, ch)
		} else if isClosing {
			if len(stack) > 0 && stack[len(stack)-1] == openBracket {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		}
	}
	return len(stack) == 0
}

func main() {
	fmt.Print("Enter expression: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := scanner.Text()
		if !isValid(input) {
			fmt.Println("invalid brackets")
			return
		}
		tokens := split(input)
		group := groupTokens(tokens)
		head := convert(group)

		print_list(head)
		fmt.Println()

		result := evalPNR(head)
		print_array(result)
		fmt.Println()
	}

}

// 1 + 2
// 1 2 + - обратная Польская запись

// 1 2 + 3 -

// (3 + 2) * 4
// 3 2 + 4 *

// 4 * (3 + 2)
// 4 3 2 + *

// (3 + 2) * (1 + 4)
// 3 2 + 1 4 + *

// HW 1: дописать функции конвертации и печати этого списка - done
// посмотреть на вики - алгоритм вычисления обратной польской записи (stack, slice/list без разницы) - done
// написать функцию которая берет список и возвращает число(вычислитель обратной польской записи) - done

// Clojure диалект LISP
// SKIM - среда DR racket для работы с книгой Structure and Interpretation of Computer Programs(SICP) -> https://web.mit.edu/6.001/6.037/sicp.pdf)

// HW 2: реализовать свой split(), для считывания с клавиатуры выражения, которое надо сконвертировать в список
// split должен нормально реагировать когда есть лишние пробелы(trim), включая лишний пробел на конце строки
// -> функция конвертации строки в список

// программа должна печатать шаги которые она делает, при каждом действии выводить стек и остаток программы, который еще не вычислен

// HW 3: конвертацию из строки в список с подсписками
// перед этим потренироваться на задачке: нужно выяснить что скобки сбалансированы в записи типа [1 2 3] * [1 2 3]
// у каждой открывающей есть своя закрывающая
// подсказка: для этого нужен стэк
// split надо модифицировать так, чтобы квадратные скобки воспринимал как пробелы, но при этом добавлял в результирующий массив

// HW 4: отладить операцию cons
// на этом же языке программы:
// 1. есть список [1 2 3 4] нужно преобразовать его в [1 3 4] (удалить второй элемент)
// 2. тоже самое, только переставить первые два элемента местами [1 2 3 4] -> [2 1 3 4]
// добавить на Go, реакцию остановки, при пустом списке(напр. first/rest нельзя использовать если список пустой)
// проверки если арифметические операции применяются не к числам, писать ошибку - программа не должна падать от ошибки Go, она должна падать под моим контролем()
