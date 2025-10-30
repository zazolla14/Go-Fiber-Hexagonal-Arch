#!/bin/sh

#!/bin/bash

SRC_DIR="internal/ports"

find "$SRC_DIR" -type f -name '*.go' ! -name '*_test.go' ! -name '*_mock.go' | while read -r src_file; do
    # Get the relative path from SRC_DIR
    rel_path="${src_file#$SRC_DIR/}"
    # Get the directory and filename
    dir_path=$(dirname "$rel_path")
    file_name=$(basename "$rel_path" .go)

    # Print
    echo "Processing file: $src_file"
    echo "Relative path: $rel_path"
    echo "Directory path: $dir_path"

    # Create destination directory if it doesn't exist
    mkdir -p "${SRC_DIR}/$dir_path/mock"
    # Generate mock for each interface in the file
    mockgen -source="$src_file" -destination "$SRC_DIR/$dir_path/mock/${file_name}_mock.go" -package=mock
done