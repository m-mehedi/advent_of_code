Since you've already passed the task, here are **cleaner and more idiomatic Go alternatives** for your code, along with explanations of why they might be preferable:

---

### **1. Avoid Global State (Your Current Approach)**

Your current code uses a pointer (`*[]byte`) to modify `seq`. While this works, it's better to **avoid side effects** where possible.

#### **Better: Return the New Slice**

```go
func position(seq []byte, target byte) (int, []byte) {
    pos := slices.Index(seq, target)
    if pos > 0 {
        newSeq := append(seq[pos:], seq[:pos]...)
        return pos, newSeq
    }
    return 6, seq
}

func main() {
    seq := []byte("roygbv")
    steps := 0
    for _, v := range target {
        pos, seq := position(seq, v)
        steps += pos
    }
    fmt.Println(steps)
}
```

**Why?**

- No pointer needed.
- Clearer function signature (returns both the position and the new slice).
- Easier to test and reason about.

---

### **2. Use a Struct to Encapsulate State**

If you need to track `seq` and other state (e.g., steps), a struct can make the code more organized.

#### **Example:**

```go
type Rotator struct {
    seq   []byte
    steps int
}

func (r *Rotator) position(target byte) int {
    pos := slices.Index(r.seq, target)
    if pos > 0 {
        r.seq = append(r.seq[pos:], r.seq[:pos]...)
        r.steps += pos
        return pos
    }
    r.steps += 6
    return 6
}

func main() {
    rotator := Rotator{seq: []byte("roygbv")}
    for _, v := range target {
        rotator.position(v)
    }
    fmt.Println(rotator.steps)
}
```

**Why?**

- Encapsulates `seq` and `steps` in a single struct.
- Methods (`position`) are more intuitive.
- Easier to extend (e.g., add more state or methods).

---

### **3. Precompute the Rotations**

If the input is small, you could precompute all possible rotations and use a map for O(1) lookups.

#### **Example:**

```go
func precomputeRotations(seq []byte) map[byte]int {
    rotations := make(map[byte]int)
    n := len(seq)
    for i := 0; i < n; i++ {
        rotations[seq[i]] = i
    }
    return rotations
}

func main() {
    seq := []byte("roygbv")
    rotations := precomputeRotations(seq)
    steps := 0
    for _, v := range target {
        steps += rotations[v]
    }
    fmt.Println(steps)
}
```

**Why?**

- O(1) lookups (faster for large inputs).
- No need to modify `seq` repeatedly.
- Simpler logic.

---

### **4. Use a String Instead of `[]byte`**

If you don't need to modify the sequence, use a `string` instead of `[]byte`. Strings are immutable, so you avoid side effects entirely.

#### **Example:**

```go
func position(seq string, target byte) (int, string) {
    pos := strings.IndexByte(seq, target)
    if pos > 0 {
        newSeq := seq[pos:] + seq[:pos]
        return pos, newSeq
    }
    return 6, seq
}

func main() {
    seq := "roygbv"
    steps := 0
    for _, v := range target {
        pos, seq := position(seq, v)
        steps += pos
    }
    fmt.Println(steps)
}
```

**Why?**

- No need for pointers or slices.
- Immutable by design (safer).
- Cleaner syntax for concatenation (`+` instead of `append`).

---

### **5. Use `strings.Index` Instead of `slices.Index`**

If you're working with strings, `strings.Index` is more idiomatic than `slices.Index` for `[]byte`.

#### **Example:**

```go
pos := strings.Index(string(seq), string(target))
```

**Why?**

- More readable.
- No need to convert between `[]byte` and `string`.

---

### **Final Recommendation**

For your specific use case:

1. **If you need to modify `seq`**, use the **struct approach** (Option 2). It's clean and extensible.
2. **If you don't need to modify `seq`**, use **Option 4 (strings)**. It's simpler and safer.
3. **If performance is critical**, use **Option 3 (precompute rotations)**.
