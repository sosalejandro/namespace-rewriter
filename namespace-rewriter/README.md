# Namespace Rewriter

Namespace Rewriter is a command-line tool designed to facilitate the replacement of specified strings across multiple files within a given directory. This tool is useful for developers who need to refactor code or update namespaces in large codebases.

## Features

- Replace occurrences of a target string with a replacement string in all files within a specified directory.
- Supports both direct command-line arguments and configuration via a YAML file.
- Concurrent processing of files for improved performance.

## Installation

To install the Namespace Rewriter, clone the repository and build the application:

```bash
git clone <repository-url>
cd namespace-rewriter
go build -o namespace-rewriter ./cmd/namespace-rewriter
```

## Usage

You can run the Namespace Rewriter using the following command:

```bash
./namespace-rewriter --rootDir <path> --searchString <target_string> --replaceString <replacement_string>
```

Alternatively, you can specify a YAML configuration file:

```bash
./namespace-rewriter --config <path_to_config.yaml>
```

## Configuration File Format

If you choose to use a YAML configuration file, it should be structured as follows:

```yaml
rootDir: "./path/to/folder"
searchString: "old_namespace"
replaceString: "new_namespace"
```

## Examples

1. Replace strings using command-line arguments:

```bash
./namespace-rewriter --rootDir ./src --searchString old_namespace --replaceString new_namespace
```

2. Replace strings using a configuration file:

```bash
./namespace-rewriter --config ./config.yaml
```

## Contributing

Contributions are welcome! Please open an issue or submit a pull request for any enhancements or bug fixes.

## License

This project is licensed under the MIT License. See the LICENSE file for more details.