package piscine

import f "fmt"

func QuadB(x, y int) {

	if x < 0 || y < 0 {
		return
	}
	for rows := 1; rows <= y; rows++ {

		for columns := 1; columns <= x; columns++ {

			if rows == 1 && columns == 1 {

				f.Print("/")

			} else if rows == 1 && columns == x {

				f.Print("\\")

			} else if rows == y && columns == 1 {

				f.Print("\\")

			} else if rows == y && columns == x {

				f.Print("/")
			} else if rows == 1 || rows == y || columns == 1 || columns == x {
				f.Print("*")
			} else {
				f.Print(" ")
			}
		}
		f.Print("\n")
	}
}
