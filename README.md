# League Backend Challenge

In main.go you will find a basic web server written in GoLang. It accepts a single request _/echo_. Extend the webservice with the ability to perform the following operations

Given an uploaded csv file
```
1,2,3
4,5,6
7,8,9
```

1. Echo (given)
    - Return the matrix as a string in matrix format.
    
    ```
    // Expected output
    1,2,3
    4,5,6
    7,8,9
    ``` 
2. Invert
    - Return the matrix as a string in matrix format where the columns and rows are inverted
    ```
    // Expected output
    1,4,7
    2,5,8
    3,6,9
    ``` 
3. Flatten
    - Return the matrix as a 1 line string, with values separated by commas.
    ```
    // Expected output
    1,2,3,4,5,6,7,8,9
    ``` 
4. Sum
    - Return the sum of the integers in the matrix
    ```
    // Expected output
    45
    ``` 
5. Multiply
    - Return the product of the integers in the matrix
    ```
    // Expected output
    362880
    ``` 

The input file to these functions is a matrix, of any dimension where the number of rows are equal to the number of columns (square). Each value is an integer, and there is no header row. matrix.csv is example valid input.  

# Building and Running the Solution

- Go 1.25.5 or later installed on your system

Option 1: Run Directly

```bash
go run .
```

The server will start on `http://localhost:8080`

Option 2: Build Executable

```bash
go build -o matrix-server

# this creates matrix-server.exe

# Run the executable
matrix-server.exe

```

## Testing the Endpoints

Once the server is running, you can test all endpoints using curl:

1. Echo Endpoint
```bash
curl -F 'file=@matrix.csv' "http://localhost:8080/echo"
```
Expected output:
```
1,2,3
4,5,6
7,8,9
```

2. Invert Endpoint
```bash
curl -F 'file=@matrix.csv' "http://localhost:8080/invert"
```
Expected output:
```
1,4,7
2,5,8
3,6,9
```

3. Flatten Endpoint
```bash
curl -F 'file=@matrix.csv' "http://localhost:8080/flatten"
```
Expected output:
```
1,2,3,4,5,6,7,8,9
```

4. Sum Endpoint
```bash
curl -F 'file=@matrix.csv' "http://localhost:8080/sum"
```
Expected output:
```
45
```

5. Multiply Endpoint
```bash
curl -F 'file=@matrix.csv' "http://localhost:8080/multiply"
```
Expected output:
```
362880
```
```

## Error Handling

The server provides helpful error messages for invalid inputs:
- **Missing file**: Returns error if no file is uploaded
- **Invalid CSV**: Returns error if CSV cannot be parsed
- **Non-square matrix**: Returns error if matrix is not square
- **Invalid integers**: Returns error with location of invalid value

## Troubleshooting

Port already in use:
If port 8080 is already in use, modify the port in `main.go`:
```go
http.ListenAndServe(":8080", nil)  // Change 8080 to your preferred port
```

Go version issues:
Ensure you have Go 1.25.5 or later:
```bash
go version
```

Module issues:
If you encounter module-related errors:
```bash
go mod tidy
```

## What we're looking for

- The solution runs
- The solution performs all cases correctly
- The code is easy to read
- The code is reasonably documented
- The code is tested
- The code is robust and handles invalid input and provides helpful error messages
