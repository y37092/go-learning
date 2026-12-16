# 第 1 周笔记：defer、error、interface

## 一、defer

### 1. 它是什么

`defer`是Go语言中的延迟执行机制。它可以让一个函数调用起来，但暂时不执行，而是当函数即将返回时执行。
常见用途是释放资源，例如关闭文件、关闭数据库连接、解锁互斥锁等。

### 2. 为什么需要它

有些操作在使用完资源后必须执行，把资源释放出来。
如果不使用`defer`，就需要在每个可能退出的位置手动调用`Close()`。代码容易遗漏，也不方便维护。
使用`defer`后，可以在申请资源的时候就安排好释放操作，减少遗漏。

### 3. 怎么用

```go
func main() {
    x := 1
    defer fmt.Println("defer:", x)
    x = 2
    defer fmt.Println("最后执行")
    fmt.Println("函数执行中")
}
```

输出：

```text
函数执行中
最后执行
defer: 1
```

说明：

- `defer`的执行顺序是*后进先出(LIFO)*，类似栈。
- `defer fmt.Println("defer:", x)`的参数`x`在声明时就已经计算，因此输出的是`1`，而不是`2`。
- 所有`defer`都会在当前函数返回前执行。

### 4. 容易踩的坑

#### 坑1：多个defer的执行顺序和书写顺序相反

```go
defer fmt.Println(1)
defer fmt.Println(2)
defer fmt.Println(3)
```

输出：

```text
3
2
1
```

#### 坑2：defer的参数通常在声明时计算，而不是执行时计算

```go
x := 10
defer fmt.Println(x)
x = 20
```

输出`10`。

如果使用闭包，则可以读取执行时的变量值：

```go
x := 10
defer func() {
    fmt.Println(x)
}()
x = 20
```

输出`20`。

#### 坑3：循环中的defer不会在每次循环结束时执行

```go
for i := 0; i < 3; i++ {
    defer fmt.Println(i)
}
```

三个`defer`会一直保留到当前函数返回时才执行，输出：

```text
2
1
0
```

如果循环中不断打开文件并使用`defer file.Close()`，文件可能一直不能及时关闭，最终耗尽文件描述符。

解决方法：把每次循环的操作放进一个独立函数，让资源在该函数返回时释放。

#### 坑4：`os.Exit()`不会执行defer

正常的`return`和发生`panic`时，已经注册的defer都会执行；但调用`os.Exit()`直接终止程序，不会执行defer。

### 对照后修正

原来我以为defer例子的输出中是`defer:1`，其实`Println`会在多个参数之间加一个空格。

---

## 二、error

### 1. 它是什么

error 是 Go 语言内置的一个接口类型，用来表示程序执行过程中发生的错误。

它的定义非常简单：

```go
type error interface {
    Error() string
}
```

只要一个类型实现了 `Error() string` 方法，它就可以作为一个 error 使用。

### 2. 为什么需要它

程序运行时可能遇到各种问题，例如：

- 文件不存在
- 数据库连接失败
- 网络请求超时
- 用户输入不合法

如果没有错误处理机制，程序可能无法准确判断操作是否成功，也无法向调用者说明失败的原因。

Go通常通过返回值返回错误：

```go
result, err := doSomething()
```

调用者可以根据`err`是否为`nil`判断操作是否成功。

### 3. 怎么用

```go
var ErrNotFound = errors.New("找不到数据")

func find() error {
    return fmt.Errorf("查询失败：%w", ErrNotFound)
}

func main() {
    err := find()
    fmt.Println(err)
    fmt.Println(errors.Is(err, ErrNotFound))
}
```

输出：

```text
查询失败：找不到数据
true
```

说明：

- `errors.New()`可以创建一个简单错误。
- `fmt.Errorf()`可以为错误添加上下文信息。
- `%w`可以包装原始错误，使错误仍然可以被追踪。
- `errors.Is()`可以判断一个错误是否是指定错误，或是否包装了指定错误。

#### `%w`和`%v`的区别

两者都可以在错误信息中显示原始错误，但作用不同：

| 格式 | 作用 | 是否保留错误链 |
| :----: | :----: | :----: |
| `%w` | 包装错误 | 是 |
| `%v` | 格式化错误信息 | 否 |

例如：

```go
fmt.Errorf("查询失败：%w", err)
```

可以继续使用`errors.Is()`找到被包装的原始错误。

```go
fmt.Errorf("查询失败：%v", err)
```

只能把错误转换成字符串，不保留原始错误关系。

#### `errors.Is()` 和 `errors.As()` 的区别

- `errors.Is()` 用于判断错误是否属于某个指定错误
- `errors.As()` 用于判断错误链中是否存在某种错误类型，并提取对应错误

### 4. 容易踩的坑

#### 坑1：忽略错误返回值

```go
file, _ := os.Open("test.txt")
```

这里忽略了错误。如果文件不存在，file 可能是 nil，后续操作就可能出问题。

通常应该写成：

```go
file, err := os.Open("test.txt")
if err != nil {
    return err
}
defer file.Close()
```

#### 坑2：混淆`%w`和`%v`

如果希望调用者继续使用`errors.Is()`或`errors.As()`判断底层错误，就应该使用`%w`包装，而不是`%v`。

#### 坑3：在每一层都打印错误，造成重复日志

例如底层函数打印一次，上层函数又打印一次，最终可能出现很多重复错误信息。

通常建议：

- 底层函数：添加上下文并返回错误。
- 中间层函数：根据需要继续包装并返回错误。
- 最外层处理位置：记录日志或向用户展示错误。

#### 坑4：混淆`nil`和包含`nil`指针的error

```go
var p *os.PathError = nil
var err error = p
fmt.Println(err == nil)
```

输出：

```text
false
```

因为`err`接口内部包含了具体类型`*os.PathError`，所以它并不等于真正的`nil`接口。

这是 Go 中比较经典的接口陷阱。

### 对照后修正

- error.Is 写成了 errors.Is，包名是 errors。
- 原来漏了「为什么需要它」这一节。
- 原来没有写出「error 本身是一个接口」这个核心点。


---

## 三、interface

### 1. 它是什么

`interface`（接口）是一种类型，它规定了某些方法必须存在，但不规定具体由谁来实现。

可以把接口理解为一份方法清单：只要某个类型实现了接口要求的所有方法，就可以使用这个接口。

### 2. 为什么需要它

假设程序中有猫、狗、鸟等不同类型，它们都有一个共同的行为：发出声音。

如果没有接口，就可能需要为每种类型分别编写处理函数。

使用接口后，可以编写一个通用函数，只要传入的类型实现了对应接口，就可以调用。

这样可以减少代码重复，并降低模块之间的耦合。

### 3. 怎么用

```go
type Speaker interface {
    Speak() string
}

type Dog struct{}

func (Dog) Speak() string {
    return "汪汪"
}

func say(s Speaker) {
    fmt.Println(s.Speak())
}

func main() {
    dog := Dog{}
    say(dog)
}
```

输出：

```text
汪汪
```

说明：

- `Speaker` 接口要求实现 `Speak() string` 方法。
- `Dog` 实现了这个方法，因此它自动满足 `Speaker` 接口。
- `say()` 不关心具体传入的是狗还是其他类型，只关心它是否实现了 `Speaker`。

这就是 Go 的隐式实现接口。

### 4. 容易踩的坑

#### 坑1：Go接口是隐式实现的，不需要显式声明

只要类型实现了接口要求的全部方法，就自动满足接口。

例如：

```go
type Reader interface {
    Read() string
}

type File struct{}

func (File) Read() string {
    return "读取文件"
}
```

`File`自动实现了`Reader`，不需要额外写实现声明。

#### 坑2：指针接收者会影响接口实现

```go
type Speaker interface {
    Speak()
}

type Dog struct{}

func (d *Dog) Speak() {
    fmt.Println("汪汪")
}
```

这里`Speak()`使用的是指针接收者，因此：

```go
var s Speaker = &Dog{} // 正确
var s Speaker = Dog{}  // 编译错误
```

原因是：

- `*Dog` 实现了 `Speaker`
- `Dog` 一定没有 `Speaker`
- 方法接收者是 `*Dog` 时，不能直接认为 `Dog` 也实现了该接口

#### 坑3：直接进行类型断言可能引发panic

下面这种写法有风险：

```go
dog := s.(Dog)
```

如果`s`实际存储的不是`Dog`，程序就会`panic`。

更安全的写法是：

```go
dog, ok := s.(Dog)
if ok {
    fmt.Println(dog)
}
```

即使用 `value, ok` 的形式进行判断。

#### 坑4：接口中的`nil`不一定是真正的`nil`

例如：

```go
var p *Dog = nil
var s Speaker = p

fmt.Println(s == nil)
```

输出：

```text
false
```

因为接口内部已经存储了具体类型`*Dog`，即使对应的指针值是`nil`，接口本身也不等于`nil`。

#### 坑5：接口方法必须完全匹配

接口要求的方法，其方法名、参数类型、参数数量和返回值都必须一致。

例如接口定义的是：

```go
type Speaker interface {
    Speak() string
}
```

那么下面这个方法不能满足它：

```go
func (Dog) Speak() {}
```

因为返回值不一致。

### 对照后修正

原来我以为`Dog`没有实现`Speaker`，其实是一定没有，因为`Dog`的方法集只包含值接收者的方法，没有`Speak`，所以编译器才会报错。
