package main

import "fmt"

type Matrix struct {
	data [][]int
	rows int
	cols int
}

func createMatrix(rows, cols int) Matrix {
	data := make([][]int, rows)
	for i := range data {
		data[i] = make([]int, cols)
	}
	return Matrix{data: data, rows: rows, cols: cols}
}

func inputMatrix(size int) Matrix {
	matrix := createMatrix(size, size)
	fmt.Printf("Введите матрицу %dx%d:\n", size, size)
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			fmt.Scan(&matrix.data[i][j])
		}
	}
	return matrix
}

func printMatrix(matrix Matrix) {
	for i := 0; i < matrix.rows; i++ {
		for j := 0; j < matrix.cols; j++ {
			fmt.Printf("%d ", matrix.data[i][j])
		}
		fmt.Println()
	}
}

func addMatrices(a, b Matrix) Matrix {
	if a.rows != b.rows || a.cols != b.cols {
		panic("Матрицы должны быть одного размера")
	}

	result := createMatrix(a.rows, a.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < a.cols; j++ {
			result.data[i][j] = a.data[i][j] + b.data[i][j]
		}
	}
	return result
}

func multiplyMatrixByScalar(matrix Matrix, scalar int) Matrix {
	result := createMatrix(matrix.rows, matrix.cols)
	for i := 0; i < matrix.rows; i++ {
		for j := 0; j < matrix.cols; j++ {
			result.data[i][j] = matrix.data[i][j] * scalar
		}
	}
	return result
}

func multiplyMatrices(a, b Matrix) Matrix {
	if a.cols != b.rows {
		panic("Количество столбцов первой матрицы должно равняться количеству строк второй матрицы")
	}

	result := createMatrix(a.rows, b.cols)
	for i := 0; i < a.rows; i++ {
		for j := 0; j < b.cols; j++ {
			for k := 0; k < a.cols; k++ {
				result.data[i][j] += a.data[i][k] * b.data[k][j]
			}
		}
	}
	return result
}

func main() {
	var choice int

	for {
		fmt.Println("--- Калькулятор матриц ---")
		fmt.Println("1. Сложить 2 матрицы")
		fmt.Println("2. Умножить матрицу на число")
		fmt.Println("3. Умножить матрицы")
		fmt.Println("4. Выйти")
		fmt.Print("Выберите действие (1-4): ")
		fmt.Scan(&choice)

		if choice == 4 {
			fmt.Println("Выход.")
			break
		}

		if choice < 1 || choice > 3 {
			fmt.Println("Неверный выбор. Попробуйте снова.")
			fmt.Println()
			continue
		}

		var size int
		fmt.Print("Выберите размерность (2 или 3): ")
		fmt.Scan(&size)

		if size != 2 && size != 3 {
			fmt.Println("Поддерживаются только размеры 2 и 3.")
			fmt.Println()
			continue
		}

		switch choice {
		case 1:
			fmt.Println("Первая матрица:")
			matrix1 := inputMatrix(size)
			fmt.Println("Вторая матрица:")
			matrix2 := inputMatrix(size)

			result := addMatrices(matrix1, matrix2)
			fmt.Println("Результат сложения:")
			printMatrix(result)

		case 2:
			matrix := inputMatrix(size)

			var scalar int
			fmt.Print("Введите число, на которое нужно умножить: ")
			fmt.Scan(&scalar)

			result := multiplyMatrixByScalar(matrix, scalar)
			fmt.Println("Результат умножения на число:")
			printMatrix(result)

		case 3:
			fmt.Println("Первая матрица:")
			matrix1 := inputMatrix(size)
			fmt.Println("Вторая матрица:")
			matrix2 := inputMatrix(size)

			result := multiplyMatrices(matrix1, matrix2)
			fmt.Println("Результат умножения матриц:")
			printMatrix(result)
		}

		fmt.Println()
	}
}
