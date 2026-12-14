package main

type IntArray []int
type IntMatrix [][]int

type Processor interface {
	Process()
}

func (array *IntArray) Process() {
	odd := (*array)[:0]
	for _, value := range *array {
		if value%2 != 0 {
			odd = append(odd, value)
		}
	}
	*array = odd
}

func (matrix IntMatrix) Process() {
	if len(matrix) < 2 {
		return
	}
	for column := 1; column < len(matrix[0]); column += 2 {
		for top := 0; top < len(matrix)/2; top++ {
			bottom := len(matrix) - 1 - top
			matrix[top][column], matrix[bottom][column] =
				matrix[bottom][column], matrix[top][column]
		}
	}
}

type dataSet struct {
	array  IntArray
	matrix IntMatrix
}

func (data dataSet) clone() dataSet {
	matrix := make(IntMatrix, len(data.matrix))
	for i, row := range data.matrix {
		matrix[i] = append([]int(nil), row...)
	}
	return dataSet{append(IntArray{}, data.array...), matrix}
}
