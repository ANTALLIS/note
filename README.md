# note

A simple command-line note list manager that organizes tasks by category.

## Overview

`note` is a lightweight tool for managing your tasks directly from the terminal. It stores your notes in plain text files organized by category, making them easy to read, edit, and version control.

All notes are stored in `~/.note/` as separate `.note` files for each category.

## Installation

```bash
go build -o note
# Move to somewhere in your PATH, e.g.:
sudo mv note /usr/local/bin/
```

## Usage

### Add a task to a category
```bash
note life buy groceries and walk the dog
```
This appends `[ ] buy groceries and walk the dog` to `~/.note/life.note`

### List tasks in a category
```bash
note life
```
Displays all tasks in the "life" category.

### List all categories
```bash
note list
```
Shows all available note categories.

### Other commands
```bash
note help       # Display help text
note version    # Show version information
```

## Examples

```bash
# Add work tasks
note work finish quarterly report
note work schedule team meeting

# Add personal tasks
note life call mom
note life fix leaky faucet

# View work notes
note work

# See all your categories
note list
```

## File Format

notes are stored as plain text files with checkboxes:
```
[ ] buy groceries and walk the dog
[ ] finish quarterly report
[ ] call mom
```

You can manually edit these files in `~/.note/` with any text editor.

## Author

Written by Antonio Allis

## License

Version 0.1.0

