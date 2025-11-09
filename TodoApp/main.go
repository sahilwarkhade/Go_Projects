package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

// 🎨 Color Helper Functions
func Red(text string) string    { return "\033[31m" + text + "\033[0m" }
func Green(text string) string  { return "\033[32m" + text + "\033[0m" }
func Yellow(text string) string { return "\033[33m" + text + "\033[0m" }
func Blue(text string) string   { return "\033[34m" + text + "\033[0m" }
func Cyan(text string) string   { return "\033[36m" + text + "\033[0m" }

// 💾 Save Todos to File
func saveTodos(todos []string) {
    data := strings.Join(todos, "\n")
    err := os.WriteFile("todos.txt", []byte(data), 0644)
    if err != nil {
        fmt.Println(Red("❌ Error saving todos:"), err)
        return
    }
}

// 📂 Load Todos from File
func loadTodos() []string {
    data, err := os.ReadFile("todos.txt")
    if err != nil {
        if os.IsNotExist(err) {
            return []string{}
        }
        fmt.Println(Red("❌ Error reading file:"), err)
        return []string{}
    }

    content := strings.TrimSpace(string(data))
    if content == "" {
        return []string{}
    }
    return strings.Split(content, "\n")
}

// 📝 Insert Todo
func insertTodo(todos []string, reader *bufio.Reader) []string {
    fmt.Println(Blue("\n📝 Enter your new todo:"))
    fmt.Print("> ")
    todo, _ := reader.ReadString('\n')
    todo = strings.TrimSpace(todo)

    if todo == "" {
        fmt.Println(Red("⚠️  Empty todo not added."))
        return todos
    }

    todos = append(todos, todo)
    saveTodos(todos)
    fmt.Println(Green("✅ Todo added successfully!"))
    return todos
}

// 📋 View Todos
func getList(todos []string) {
    fmt.Println(Yellow("\n📋 Your Todo List:"))
    if len(todos) == 0 {
        fmt.Println(Red("No todos yet!"))
        return
    }

    for i, todo := range todos {
        fmt.Printf("%s %d. %s\n", Cyan("👉"), i+1, todo)
    }
}

// 🗑️ Delete Todo
func deleteTodo(todos []string, reader *bufio.Reader) []string {
    if len(todos) == 0 {
        fmt.Println(Red("❌ No todos to delete."))
        return todos
    }

    getList(todos)
    fmt.Println(Blue("\nEnter the number of the todo to delete:"))
    fmt.Print("> ")

    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    var index int
    fmt.Sscanf(input, "%d", &index)

    if index < 1 || index > len(todos) {
        fmt.Println(Red("⚠️  Invalid index."))
        return todos
    }

    fmt.Printf(Green("🗑️  Deleted: %s\n"), todos[index-1])
    todos = append(todos[:index-1], todos[index:]...)
    saveTodos(todos)
    return todos
}

// 🧹 Clear All Todos
func clearList(todos []string) []string {
    if len(todos) == 0 {
        fmt.Println(Red("⚠️  No todos to clear."))
        return todos
    }

    todos = []string{}
    saveTodos(todos)
    fmt.Println(Green("🧹 All todos cleared!"))
    return todos
}

func main() {
    todos := loadTodos()
    reader := bufio.NewReader(os.Stdin)

    for {
        fmt.Println("\n" + strings.Repeat("=", 40))
        fmt.Println(Cyan("🧠  GO TODO APP"))
        fmt.Println(strings.Repeat("=", 40))
        fmt.Println(Yellow("1) Add Todo"))
        fmt.Println(Yellow("2) View Todos"))
        fmt.Println(Yellow("3) Delete Todo"))
        fmt.Println(Yellow("4) Clear All"))
        fmt.Println(Yellow("5) Exit"))
        fmt.Println(strings.Repeat("-", 40))
        fmt.Print(Blue("Choose an option: "))

        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)

        switch input {
        case "1":
            todos = insertTodo(todos, reader)
        case "2":
            getList(todos)
        case "3":
            todos = deleteTodo(todos, reader)
        case "4":
            todos = clearList(todos)
        case "5":
            fmt.Println(Green("\n👋 Exiting... Goodbye!"))
            return
        default:
            fmt.Println(Red("⚠️  Invalid option. Try again."))
        }
    }
}
