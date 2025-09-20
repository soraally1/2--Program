# Letter Counter Program

A Go program that counts and displays statistics of all characters in text files.

## Features

- 🔍 **Automatic File Discovery**: Scans the `input` folder for all `.txt` files
- 📋 **Interactive File Selection**: Choose from a numbered list of available files
- 📊 **Character Statistics**: Counts all characters including letters, numbers, symbols, and spaces
- 🔤 **Sorted Output**: Displays results in alphabetical order
- ✅ **Input Validation**: Handles invalid file selections gracefully
- 🛡️ **Error Handling**: Robust error handling for file operations

## Project Structure

```
2# Program/
├── main.go          # Main program file
├── input/           # Input folder for text files
│   ├── NamaSiswa.txt
│   ├── SampleData.txt
│   └── TestFile.txt
├── output/          # Output folder (for future use)
└── README.md        # This file
```

## Prerequisites

- Go 1.19 or higher installed on your system
- Text files with `.txt` extension in the `input` folder

## Installation

1. Clone or download this repository
2. Navigate to the project directory:
   ```bash
   cd "2# Program"
   ```

## Usage

1. **Prepare your text files**: Place any `.txt` files you want to analyze in the `input` folder

2. **Run the program**:
   ```bash
   go run main.go
   ```

3. **Select a file**: The program will display all available `.txt` files and prompt you to choose one:
   ```
   File yang tersedia di folder input:
   1. NamaSiswa.txt
   2. SampleData.txt
   3. TestFile.txt
   Pilih nomor file (1-3): 
   ```

4. **View results**: The program will display character statistics:
   ```
   Nama file: NamaSiswa
   --------------
   Statistik huruf:
   ------------
   A: 4
   B: 2
   C: 2
   ...
   --------------
   ```

## Example Output

```
File yang tersedia di folder input:
1. NamaSiswa.txt
2. SampleData.txt
3. TestFile.txt
Pilih nomor file (1-3): 1
Nama file: NamaSiswa
--------------
Statistik huruf:
------------
 : 26
0: 1
1: 1
2: 1
3: 1
4: 1
5: 1
6: 1
7: 1
8: 1
9: 1
A: 4
B: 2
C: 2
D: 4
E: 2
F: 4
G: 2
H: 2
I: 2
J: 2
K: 4
L: 2
M: 5
N: 3
O: 2
P: 7
Q: 2
R: 3
S: 9
T: 2
U: 2
V: 2
W: 3
X: 2
Y: 2
Z: 2
a: 50
b: 1
c: 2
d: 8
e: 9
f: 1
g: 2
h: 6
i: 35
j: 3
k: 5
l: 4
m: 6
n: 17
o: 12
p: 1
q: 2
r: 25
s: 6
t: 13
u: 12
v: 1
w: 4
x: 1
y: 6
z: 2
-------------
```

## Sample Files

The program comes with three sample text files:

- **NamaSiswa.txt**: Contains Indonesian names and character sets
- **SampleData.txt**: Lorem ipsum text for testing
- **TestFile.txt**: Contains various character types including numbers and symbols

## How It Works

1. **File Discovery**: The program scans the `input` directory for all files with `.txt` extension
2. **User Interface**: Displays a numbered list of available files for user selection
3. **File Processing**: Opens the selected file and reads it line by line
4. **Character Counting**: Iterates through each character and maintains a count in a map
5. **Result Display**: Sorts characters alphabetically and displays the statistics

## Error Handling

The program handles various error scenarios:

- **No files found**: Displays message if no `.txt` files exist in input folder
- **Invalid selection**: Prompts for valid input if user selects invalid file number
- **File read errors**: Displays appropriate error messages for file access issues
- **Directory errors**: Handles cases where input directory cannot be read

## Building the Program

To build an executable:

```bash
go build -o letter-counter main.go
```

Then run:
```bash
./letter-counter
```

## Requirements

- **Go Version**: 1.19 or higher
- **Operating System**: Windows, macOS, or Linux
- **File Format**: Text files with `.txt` extension

## License

This project is open source and available under the MIT License.

## Contributing

Feel free to submit issues and enhancement requests!

## Author

Created as a Go programming exercise for character counting and file processing.
