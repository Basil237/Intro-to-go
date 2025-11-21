Simple Pattern Matching in Go




This program demonstrates a minimalist recursive pattern-matching function in Go. It presents a truncated version of how regular expressions work, only allowing for two types of matches:

1. **Exact character match** (e.g., `a` matches `a`)

2. **Dot wildcard match** (e.g., `.` matches any single character)

The sole purpose here is to aid you in coming to grips with recursion, string slicing, and elementary pattern matching logic.

---

## ✅ What the Program Does

The program comes with one function definition:

```go

func isMatchSimple(s string, p string) bool

```

This function checks if:

* The string `s` corresponds to the pattern `p` **character-wise**.

* A character `.` in the pattern matches **any one character**.

* There are no repetition operators (like `*` or `+`)—**only direct matching** is possible.

### **The Core Logic**

* If the pattern is "", the string also has to be "" → **match success**.

* The function compares the first characters of both `s` and `p`.

* In case of a match (or if there is `.` in the pattern), it recurses for the remaining characters of both the string and the pattern.

* On the other hand, if the first characters differ, the function returns `false` right away.

### Example Behaviors

| String | Pattern | Result | Reason |

| ------ | ------- | ------- | -------------------------- |

| `abc` | `abc` | ✔️ true | Complete match |

| `abc` | `a.c` | ✔️ true | `.` corresponds to `b` |

| `abc` | `ab.` | ✔️ true | `.` corresponds to `c` |

| `abc` | `a.d` | ❌ false | `c` doesn't equal `d` |

| `abc` | `abcd` | ❌ false | Pattern longer than string |

---

## ▶️ How to Run the Program

Just take these easy steps:

### **1. Save the Code**

You need to have a file with the following name:

```

main.go

```

Then, paste the Go code in it.

---

### **2. Create a Go Module (Optional but recommended)**

Run the following command in the directory where `main.go` is located:

```

go mod init simple-match

```

---

### **3. Running the Program**

Use this command:

```

go run main.go

```

The output should be similar to the following:

```

'abc' matched with 'abc': true

'abc' matched with 'a.c': true

```

---

## 📌 Files in This Project

- **main.go** → The file with the pattern-matching code and test cases.

- **README.md** → A guide on how the program operates and how to execute it.

---

## ✔️ Summary

This program is a teaching tool that:

- Facilitates learning of recursion in handling strings.

- Shows pattern matching with the `.` operator.

- Illustrates the use of slicing and base cases in Go.

By the way, I can convert this into a full regex engine with `*`, `+`, `?`, or even character classes if you'd like. Just let me ​‍​‌‍​‍‌​‍​‌‍​‍‌know!
