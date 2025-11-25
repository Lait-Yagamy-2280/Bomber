package main

import (
	. "fmt"
	. "math/rand"
	. "os"
	. "strings"
)

const r = "=================================================\n"

var pole_play [][]string
var pole [][]int

func vivod_admin(mas [][]int, n, m int) {
	Print(r)
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			Printf("%2v ", mas[i][j])
		}
		Println()
	}
	Print(r)
}

func vivod_p(n, m int) {
	prob := " "
	Print(r)
	line := ""
	for t := 0; t < m; t++ {
		line = line + "+---"
	}
	line = line + "+"
	Println(line)
	for i := 0; i < n; i++ {
		if (pole_play[i][0] == "B") || (pole_play[i][0] == "F") {
			prob = ""
		}
		Print("|", prob)
		for j := 0; j < m; j++ {
			if (j+1 < m) && ((pole_play[i][j+1] == "B") || (pole_play[i][j+1] == "F")) {
				prob = ""
			} else {
				prob = " "
			}
			if pole_play[i][j] == "B" {
				Printf("%c |%v", 128163, prob)
			} else {
				if pole_play[i][j] == "F" {
					Printf("%c |%v", 128681, prob)
				} else {
					Printf("%v |%v", pole_play[i][j], prob)
				}
			}
		}
		Println()
		Println(line)
	}
	Print(r)
}

func open(com string, x, y, n, m int, klet *int, set *bool) {
	//Println("ADMIN:", com, x, y, pole_pley[x][y])
	if !((com == "O") || (com == "F") || (com == "O0") || (com == "DelF")) {
		Print(r)
		Println("Команда не распознана!")
	} else {
		if (x >= n) || (x < 0) || (y >= m) || (y < 0) {
			if !(com == "O0") {
				Print(r)
				Println("Неверные координаты!")
			}
			return
		} else {
			if (pole_play[x][y] != "?") && (com != "DelF") {
				if !(com == "O0") {
					Print(r)
					Println("Клетка уже открыта!")
				}
				return
			} else {
				if (com == "O") || (com == "O0") {
					if pole[x][y] == 0 {
						pole_play[x][y] = " "
						*klet = *klet + 1
						open("O0", x, y+1, n, m, klet, set)
						open("O0", x, y-1, n, m, klet, set)
						open("O0", x+1, y, n, m, klet, set)
						open("O0", x-1, y, n, m, klet, set)
					} else {
						if pole[x][y] == -1 {
							for i := 0; i < n; i++ {
								for j := 0; j < m; j++ {
									if pole[i][j] == 0 {
										pole_play[i][j] = " "
									} else {
										if pole[i][j] == -1 {
											pole_play[i][j] = "B"
										} else {
											pole_play[i][j] = Sprintf("%d", pole[i][j])
										}
									}
								}
							}
							*set = false
						} else {
							pole_play[x][y] = Sprintf("%d", pole[x][y])
							*klet = *klet + 1
						}
					}
				} else {
					if com == "F" {
						pole_play[x][y] = "F"
						*klet = *klet + 1
					} else {
						if com == "DelF" {
							if pole_play[x][y] == "F" {
								//Println("ADMIN YES")
								pole_play[x][y] = "?"
								*klet = *klet - 1
							} else {
								Print(r)
								Println("Тут нет флага!")
								return
							}
						}
					}
				}
			}
		}
	}
}

func zapolnenie(nx, my, bombs int) {
	for i := 0; i < nx; i++ {
		prom1 := []int{}
		prom2 := []string{}
		for j := 0; j < my; j++ {
			prom1 = append(prom1, 0)
			prom2 = append(prom2, "?")
		}
		pole = append(pole, prom1)
		pole_play = append(pole_play, prom2)
	}
	for kfact := 0; kfact < bombs; {
		tx := Intn(nx)
		ty := Intn(my)
		if pole[tx][ty] != -1 {
			kfact++
			pole[tx][ty] = -1
			for i := -1; i <= 1; i++ {
				for j := -1; j <= 1; j++ {
					if (tx+i >= 0) && (tx+i < nx) && (ty+j >= 0) && (ty+j < my) {
						if pole[tx+i][ty+j] != -1 {
							pole[tx+i][ty+j] = pole[tx+i][ty+j] + 1
						}
					}
				}
			}
		}
	}
}

func welc() {
	Print(r)
	Printf("Добро пожаловать в консольного сапёра\n")
	Print(r)
	Println("Девиз саперов: Одна нога здесь, другая там.")
	Print(r)
	Println("Управление:")
	Println("1. Открыть ячейку: O <строка> <столбец>")
	Println("2. Поставить флаг: F <строка> <столбец>")
	Println("3. Удалить флаг: DelF <строка> <столбец>")
	Println("P.s. Строки и столбцы считаются сверху вниз и слево направло начиная с 1.")
	Printf(r)
}

func settings() (int, int, int) {
	var sx, sy, kb int
	Printf("Введите высоту поля: ")
	Scan(&sx)
	Printf("Введите ширину поля: ")
	Scan(&sy)
	Printf("Введите количество бомб: ")
	Scan(&kb)
	for i := 0; kb > sx*sy-1; i++ {
		Printf("Бомб слишком много, задайте другое количество: ")
		Scan(&kb)
	}
	return sx, sy, kb
}

func result(opens, sx, sy int, flag_end bool, kwins *int) {
	vivod_p(sx, sy)
	flag_win := true
	if !(flag_end) {
		Println("...ПРОИГРАЛ...")
		Println("Был взорван на мине.")
	} else {
		for i := 0; i < sx; i++ {
			for j := 0; j < sy; j++ {
				if pole_play[i][j] == "F" {
					if pole[i][j] != -1 {
						flag_win = false
					}
				}
			}
		}
		if flag_win {
			*kwins++
			Println("!!!ПОЗДРАВЛЯЕМ!!!")
			Println("Вы успешно разминировали это поле!")
			Println("Отдыхай сапёр!")
		} else {
			Println("ТРУСИШКА")
			Println("Ты поставил лишние флаги.")
		}
	}
}

func start_new_game(kall, kwins *int) {
	var clear1 [][]int
	var clear2 [][]string
	pole = clear1
	pole_play = clear2
	var sizex, sizey, kbom, deistvie int
	sizex, sizey, kbom = 9, 9, 10
	Printf("Выберите номер действие:\n1. Запустить игру со стадартными параметрами.\n2. Запустить игру с настраиваемыми параметрами.\n3. Выйти из игры.\n")
	Printf(r)
	Scan(&deistvie)
	if deistvie == 2 {
		sizex, sizey, kbom = settings()
	} else {
		if deistvie == 3 {
			Print(r)
			Println("До новых миссий!")
			Print(r)
			Exit(0)
		}
	}
	Print(r)
	Printf("Размеры поля: %vx%v\n", sizex, sizey)
	Printf("Количество бомб: %v\n", kbom)
	Print(r)
	Println("УДАЧНОЙ ИГРЫ!")
	Print(r)
	zapolnenie(sizex, sizey, kbom)
	flag_do := true
	ko := 0
	for (ko < sizex*sizey) && (flag_do) {
		var X, Y int
		var D string
		vivod_p(sizex, sizey)
		Scan(&D, &X, &Y)
		open(D, X-1, Y-1, sizex, sizey, &ko, &flag_do)
	}
	*kall++
	result(ko, sizex, sizey, flag_do, kwins)
}

func main() {
	welc()
	repeat := true
	all := 0
	wins := 0
	for repeat {
		ans := ""
		start_new_game(&all, &wins)
		Print(r)
		Printf("Статистика текущией игровой сесии:\nПобед - %v\nПоражений - %v\n", wins, all-wins)
		Print(r)
		Print("Желаете сыграть ещё раз: Да или Нет?\n")
		Print(r)
		for !((ans == "да") || (ans == "нет")) {
			Scan(&ans)
			ans = TrimSpace(ToLower(ans))
			Print(r)
			if ans == "да" {
				Println("Отлично, запускаю новую партию!")
				repeat = true
			} else {
				if ans == "нет" {
					Println("До новой встречи!")
					repeat = false
				} else {
					Println("Не разобрал ответ, попробуйте ещё раз.")
				}
			}
		}
		Print(r)
	}
}
