# Linear Regression and Pearson Correlation Coefficient Calculator

This Go program reads numerical data from a specified file and computes the Linear Regression Line and the Pearson Correlation Coefficient for the data. The program can be executed easily from the command line.

## Features

- Reads numerical data from a text file.
- Calculates the Linear Regression Line.
- Computes the Pearson Correlation Coefficient.
- Outputs results in a user-friendly format.

## Requirements

- Go (version 1.13 or higher) installed on your system.

## Usage

1. Save the data in a text file (e.g., `data.txt`), with each number on a new line.
2. Open your terminal or command prompt.
3. Navigate to the directory containing your Go program.
4. Run the program with the command:

   ```bash
   go run main.go data.txt
   ```

Replace `path/to/data.txt` with the actual path to your data file.

## Example

Assuming your `data.txt` contains:

```
189
113
121
114
145
110
```

You would run:

```bash
go run main.go data.txt
```

## Output Format

The output will display the results as follows:

```
Linear Regression Line: y = <slope>x + <intercept>
Pearson Correlation Coefficient: <correlation_coefficient>
```

- The slope and intercept of the linear regression line are formatted to six decimal places.
- The Pearson Correlation Coefficient is displayed with ten decimal places.

## function used in the calculations
The function i used to find the linear regression line and the pearson Pearson Correlation Coefficent.
```
Linear Regression Line:= (n*summation(x*y)-summation(x)*summation(y))/(n*summation(x^2)-summation(x)^2)

```
```
the Pearson Correlation Coefficent:
denominator := (n*sumxsquare - sumx*sumx) * (n*sumysquare - sumy*sumy)
denominator = math.Sqrt(denominator)
coeficient := (n*sumxy - sumx*sumy) / denominator

```