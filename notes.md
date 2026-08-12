# Go Channels: `for range` and Blocking

**The Trap**
Ranging over a channel does not exit when the channel is empty. It blocks forever, causing a goroutine leak.

```go
func worker(ch <-chan int) {
    for val := range ch {
        process(val)
    }
    // 🚨 Execution NEVER reaches here if 'ch' is open.
}

```

**Why it hangs**
Channels are streams, not fixed arrays. If a channel is **open but empty**, Go assumes more data is coming. The consumer goroutine goes to sleep waiting for the next push.

**The Exit Rule**
A `for range` loop on a channel will ONLY exit when TWO things are true:

1. The channel has been **closed** (`close(ch)`).
2. The channel is **empty** (all remaining buffered items are drained).

**The Fix**
The **producer** must explicitly close the channel when it finishes sending. *(Never close from the consumer side).*

```go
func main() {
    ch := make(chan int, 10)
    go worker(ch) // Start consumer

    for i := 0; i < 5; i++ {
        ch <- i     // Producer sends data
    }
    
    close(ch) // ✅ FIX: Signals the consumer loop to exit once drained
}

```

```

```


## The `http.StripPrefix` Mandate

In Go, the Router (`ServeMux`) and the Disk Reader (`FileServer`) are completely isolated. They do not talk to each other.

* The Router routes the traffic, but passes the URL exactly as it received it.
* The FileServer reads the URL and assumes it exactly matches the physical folders on your hard drive.

### The Failure Case (Without Stripping)

```go
// DANGEROUS: Do not do this unless you have an actual "app" folder on your disk
fs := http.FileServer(http.Dir("."))
mux.Handle("/app/", fs)

```

1. User requests `http://localhost:8080/app/style.css`.
2. `ServeMux` routes it to `fs` because it starts with `/app/`.
3. `fs` looks at the URL: `/app/style.css`.
4. `fs` appends it to the root directory `.` and asks the OS to open `./app/style.css`.
5. If you do not physically have an `app` folder on your server, the OS returns an error, and Go returns **404 Not Found**.

### The Mechanical Fix: Middleware Mutation

Because Go enforces the Single Responsibility Principle, you must explicitly use `http.StripPrefix` to mutate the URL *between* the Router and the FileServer.

```go
func main() {
    mux := http.NewServeMux()

    // 1. The Disk Reader
    fs := http.FileServer(http.Dir("."))

    // 2. The Mutator (Middleware)
    // Intercepts the request, slices "/app" off the URL path, and hands it to 'fs'
    stripper := http.StripPrefix("/app", fs)

    // 3. The Router
    mux.Handle("/app/", stripper)
}

```

**The Successful Execution:**

1. User requests `http://localhost:8080/app/style.css`.
2. `ServeMux` routes it to `stripper`.
3. `stripper` alters the `http.Request` struct in memory, changing the URL path from `/app/style.css` to `/style.css`.
4. `stripper` passes the mutated request to `fs`.
5. `fs` appends `/style.css` to the root `.` and asks the OS to open `./style.css`.
6. The OS finds the file successfully and serves the CSS.


Here is the complete, standalone architectural note. It is designed to be read independently months from now, containing all the mechanical context needed to understand the syntactic illusion of `http.HandlerFunc`.

---

## The Syntactic Illusion of `http.HandlerFunc`

When looking at Go middleware or routing code, you will frequently see this syntax:

```go
http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    // ... custom logic ...
})

```

At first glance, this creates a logical contradiction.

1. The Go standard library states that `http.HandlerFunc` is strictly defined as taking **exactly two arguments** (`w` and `r`).
2. Visually, the `http.HandlerFunc(...)` syntax appears to be taking **exactly one argument**: the anonymous function itself.

To resolve this contradiction, you must understand a fundamental quirk of Go syntax: **Type Casting looks exactly like a Function Call.**

### 1. The Reality of Type Casting

In Go, when you convert a variable from one type to another, you use the type name followed by parentheses.

```go
myFloat := 42.5
myInt := int(myFloat) // This is a Type Cast. 

```

In the code above, `int` is not a function that takes one argument. `int` is a built-in **Type**. The syntax commands the compiler to cast `myFloat` into that type.

The exact same mechanical operation is happening with `http.HandlerFunc`.

```go
// http.HandlerFunc is a TYPE, not a function. 
// You are casting your anonymous function into this type.
http.HandlerFunc( myAnonymousFunction )

```

You are commanding the Go compiler to take your single anonymous function and cast it into the `http.HandlerFunc` type. This is why it physically takes "one argument" inside the parentheses—you are passing the single object you want to cast.

### 2. The Strict Two-Argument Signature

If `http.HandlerFunc` is just a type, why does it care about `w` and `r`?

Because in Go, you can declare custom types based on function signatures. Here is the literal standard library definition:

```go
type HandlerFunc func(ResponseWriter, *Request)

```

This definition mathematically states: *"The type `HandlerFunc` is defined as any function that accepts exactly a `ResponseWriter` and a `*Request`."*

### 3. The Compiler's Verification

When you attempt the type cast, the Go compiler intercepts the operation and verifies the "shape" of the anonymous function you provided.

---

## Go 1.22+ Method Routing (Quick Notes)

* **The Syntax:** Just prepend the HTTP verb and a space directly to your route string:
`mux.HandleFunc("GET /healthz", handler)`
`mux.HandleFunc("POST /reset", handler)`
* **The Mechanic:** If a client uses the wrong method (e.g., sending a `POST` to a `GET` route), Go automatically intercepts it and returns a **405 Method Not Allowed**. Your code is never executed.