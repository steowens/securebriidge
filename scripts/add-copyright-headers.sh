#!/bin/bash

# Script to add copyright headers to all Go files in the project

YEAR=$(date +%Y)
AUTHOR="Steve"  # Change this to your name/organization

# The copyright header
read -r -d '' HEADER << 'EOF'
// Copyright (c) YEAR AUTHOR
//
// This file is part of SecureBridge.
//
// SecureBridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// SecureBridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with SecureBridge. If not, see <https://www.gnu.org/licenses/>.

EOF

# Replace placeholders
HEADER="${HEADER//YEAR/$YEAR}"
HEADER="${HEADER//AUTHOR/$AUTHOR}"

# Function to add header to a file
add_header() {
    local file="$1"

    # Check if file already has copyright header
    if head -n 1 "$file" | grep -q "Copyright"; then
        echo "Skipping $file (already has copyright header)"
        return
    fi

    # Create temp file with header + original content
    {
        echo "$HEADER"
        cat "$file"
    } > "$file.tmp"

    # Replace original file
    mv "$file.tmp" "$file"
    echo "Added header to $file"
}

# Find all Go files and add headers
echo "Adding copyright headers to Go files..."
echo

# Process all .go files
find . -name "*.go" -type f | while read -r file; do
    # Skip vendor and bin directories
    if [[ "$file" == *"/vendor/"* ]] || [[ "$file" == *"/bin/"* ]]; then
        continue
    fi

    add_header "$file"
done

echo
echo "Done! Copyright headers added."
echo
echo "Note: Review the changes with 'git diff' before committing."
