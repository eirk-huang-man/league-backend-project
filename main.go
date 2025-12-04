package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Run with
//		go run .
// Send request with:
//		curl -F 'file=@/path/matrix.csv' "localhost:8080/echo"
//		curl -F 'file=@/path/matrix.csv' "localhost:8080/invert"
//		curl -F 'file=@/path/matrix.csv' "localhost:8080/flatten"
//		curl -F 'file=@/path/matrix.csv' "localhost:8080/sum"
//		curl -F 'file=@/path/matrix.csv' "localhost:8080/multiply"

// parseMatrix parses the uploaded CSV file and returns a matrix
func parseMatrix(r *http.Request) ([][]string, error) {
	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	return records, nil
}

// checks if the matrix is valid
func validateMatrix(matrix [][]string) error {
	if len(matrix) == 0 {
		return fmt.Errorf("matrix is empty")
	}

	rows := len(matrix)
	for i, row := range matrix {
		if len(row) != rows {
			return fmt.Errorf("matrix is not square: row %d has %d columns, expected %d", i+1, len(row), rows)
		}
	}

	return nil
}

// converts a string matrix to integers.
func parseMatrixToInts(matrix [][]string) ([][]int, error) {
	intMatrix := make([][]int, len(matrix))
	for i, row := range matrix {
		intRow := make([]int, len(row))
		for j, val := range row {
			val = strings.TrimSpace(val)
			num, err := strconv.Atoi(val)
			if err != nil {
				return nil, fmt.Errorf("invalid integer at row %d, column %d: %s", i+1, j+1, val)
			}
			intRow[j] = num
		}
		intMatrix[i] = intRow
	}
	return intMatrix, nil
}

// converts a matrix to a formatted string output.
func formatMatrix(matrix [][]string) string {
	var response strings.Builder
	for i, row := range matrix {
		response.WriteString(strings.Join(row, ","))
		if i < len(matrix)-1 {
			response.WriteString("\n")
		}
	}
	return response.String()
}

// transposes the matrix (swaps rows and columns).
func invertMatrix(matrix [][]string) [][]string {
	if len(matrix) == 0 {
		return matrix
	}

	rows := len(matrix)
	cols := len(matrix[0])
	inverted := make([][]string, cols)

	for i := 0; i < cols; i++ {
		inverted[i] = make([]string, rows)
		for j := 0; j < rows; j++ {
			inverted[i][j] = matrix[j][i]
		}
	}

	return inverted
}

// flattenMatrix converts a 2D matrix to a single line string.
func flattenMatrix(matrix [][]string) string {
	var values []string
	for _, row := range matrix {
		values = append(values, row...)
	}
	return strings.Join(values, ",")
}

// sumMatrix calculates the sum of all integers in the matrix.
func sumMatrix(intMatrix [][]int) int {
	sum := 0
	for _, row := range intMatrix {
		for _, val := range row {
			sum += val
		}
	}
	return sum
}

// calculates the product of all integers in the matrix.
func multiplyMatrix(intMatrix [][]int) int {
	product := 1
	for _, row := range intMatrix {
		for _, val := range row {
			product *= val
		}
	}
	return product
}

// writes an error response with status code.
func handleError(w http.ResponseWriter, err error, statusCode int) {
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, "error: %s", err.Error())
}

func main() {
	// Echo endpoint - returns the matrix as-is
	http.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		matrix, err := parseMatrix(r)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		if err := validateMatrix(matrix); err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, formatMatrix(matrix))
	})

	// returns the matrix with rows and columns swapped
	http.HandleFunc("/invert", func(w http.ResponseWriter, r *http.Request) {
		matrix, err := parseMatrix(r)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		if err := validateMatrix(matrix); err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		inverted := invertMatrix(matrix)
		fmt.Fprint(w, formatMatrix(inverted))
	})

	// returns the matrix as a single line
	http.HandleFunc("/flatten", func(w http.ResponseWriter, r *http.Request) {
		matrix, err := parseMatrix(r)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		if err := validateMatrix(matrix); err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, flattenMatrix(matrix))
	})

	// returns the sum of all integers in the matrix
	http.HandleFunc("/sum", func(w http.ResponseWriter, r *http.Request) {
		matrix, err := parseMatrix(r)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		if err := validateMatrix(matrix); err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		intMatrix, err := parseMatrixToInts(matrix)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		sum := sumMatrix(intMatrix)
		fmt.Fprint(w, sum)
	})

	// Multiply endpoint - returns the product of all integers in the matrix
	http.HandleFunc("/multiply", func(w http.ResponseWriter, r *http.Request) {
		matrix, err := parseMatrix(r)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		if err := validateMatrix(matrix); err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		intMatrix, err := parseMatrixToInts(matrix)
		if err != nil {
			handleError(w, err, http.StatusBadRequest)
			return
		}

		product := multiplyMatrix(intMatrix)
		fmt.Fprint(w, product)
	})

	http.ListenAndServe(":8080", nil)
}
