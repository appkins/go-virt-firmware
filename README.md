# go-virt-firmware

## Overview
The `go-virt-firmware` project is a Go implementation for parsing and managing EFI varstores in the EDK2 firmware environment. This project provides functionalities to read, parse, and write EFI variable stores, enabling users to interact with EFI variables effectively.

## Project Structure
```
go-virt-firmware
├── cmd
│   └── parser
│       └── main.go        # Entry point for the application
├── pkg
│   ├── efi
│   │   ├── guids.go       # Definitions and functions for GUIDs
│   │   ├── ucs16.go       # Functions for UCS-16 string handling
│   │   └── efivar.go      # Definitions for EFI variables
│   └── varstore
│       └── varstore.go    # Implementation of Edk2VarStore
├── go.mod                  # Module definition
├── go.sum                  # Dependency checksums
└── README.md               # Project documentation
```

## Installation
To install the project, clone the repository and navigate to the project directory:

```bash
git clone <repository-url>
cd go-virt-firmware
```

Then, run the following command to download the necessary dependencies:

```bash
go mod tidy
```

## Usage
To use the application, navigate to the `cmd/parser` directory and run the `main.go` file. You can provide the path to the EFI varstore file as a command-line argument:

```bash
go run main.go <path-to-varstore-file>
```

## Functionality
- **Reading EFI Varstores**: The application can read raw EFI varstore files and parse their contents.
- **Parsing Variables**: It identifies and extracts EFI variables from the varstore.
- **Writing EFI Varstores**: The application allows modifications to the varstore and can write the updated data back to a file.

## Contributing
Contributions are welcome! Please feel free to submit a pull request or open an issue for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.