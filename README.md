# A Tiny CLI Task Manager

## Usage

```sh
todo add <task text>         # Add a new task
todo list [-all]             # List tasks (pending by default)
todo done <id>               # Mark a task complete
todo undone <id>             # Mark a task as not done
todo rm <id>                 # Delete a task
todo clear                   # Delete all completed tasks
todo hello                   # Print a greeting
todo hello <lang>            # Greet in a specific language
todo hello -list             # List available languages
todo show path               # Show the tasks file path
```

## Environment Variables

- **TODO_FILE**: Override the tasks file path

## Examples

```sh
todo add "buy milk"
todo list
todo done 3
TODO_FILE=./tasks.json todo list -all
```