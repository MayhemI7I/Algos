# Полное руководство по многопоточности в Go для интервью

## Анализ требований к задаче

### Что ожидают от вас:
- **Время**: 1 час на решение
- **Среда**: без компилятора и подсказок
- **Доступ**: интернет разрешен, AI-ассистенты запрещены
- **Фокус**: многопоточный код, goroutines, sync пакет, каналы
- **Стиль**: код как в реальной разработке

### Ключевые навыки:
1. **Goroutines** - легковесные потоки
2. **sync пакет** - примитивы синхронизации
3. **Channels** - коммуникация между горутинами
4. **Паттерны** - типовые решения многопоточных задач

---

## 1. Goroutines - Основы

### Что такое Goroutine?
Goroutine - это легковесный поток, управляемый Go runtime. Создается с помощью ключевого слова `go`.

### Базовый синтаксис:
```go
go function() // запуск функции в отдельной горутине
go func() { // анонимная функция
    // код
}()
```

### Пример 1: Простой запуск горутин
```go
package main

import (
    "fmt"
    "time"
)

func worker(id int) {
    for i := 0; i < 3; i++ {
        fmt.Printf("Worker %d: %d\n", id, i)
        time.Sleep(time.Millisecond * 100)
    }
}

func main() {
    // Запуск горутин
    go worker(1)
    go worker(2)
    go worker(3)
    
    // Ждем завершения
    time.Sleep(time.Second)
}
```

### Ключевые особенности:
- **Легковесные**: тысячи горутин на одном потоке ОС
- **Кооперативная многозадачность**: горутины добровольно передают управление
- **Планировщик**: Go runtime управляет выполнением

---

## 2. Пакет sync - Примитивы синхронизации

### 2.1 WaitGroup - Ожидание завершения горутин

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, wg *sync.WaitGroup) {
    defer wg.Done() // Уменьшаем счетчик при завершении
    
    fmt.Printf("Worker %d starting\n", id)
    time.Sleep(time.Second)
    fmt.Printf("Worker %d done\n", id)
}

func main() {
    var wg sync.WaitGroup
    
    for i := 1; i <= 5; i++ {
        wg.Add(1) // Увеличиваем счетчик
        go worker(i, &wg)
    }
    
    wg.Wait() // Ждем завершения всех горутин
    fmt.Println("All workers completed")
}
```

### 2.2 Mutex - Взаимное исключение

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *Counter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}

func main() {
    counter := &Counter{}
    var wg sync.WaitGroup
    
    // Запускаем 1000 горутин
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }
    
    wg.Wait()
    fmt.Printf("Final counter value: %d\n", counter.Value())
}
```

### 2.3 RWMutex - Читатель-писатель

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type SafeMap struct {
    mu   sync.RWMutex
    data map[string]int
}

func (sm *SafeMap) Get(key string) (int, bool) {
    sm.mu.RLock()
    defer sm.mu.RUnlock()
    val, ok := sm.data[key]
    return val, ok
}

func (sm *SafeMap) Set(key string, value int) {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    sm.data[key] = value
}

func main() {
    sm := &SafeMap{data: make(map[string]int)}
    
    // Писатели
    go func() {
        for i := 0; i < 10; i++ {
            sm.Set(fmt.Sprintf("key%d", i), i)
            time.Sleep(time.Millisecond * 10)
        }
    }()
    
    // Читатели
    for i := 0; i < 5; i++ {
        go func(id int) {
            for j := 0; j < 10; j++ {
                if val, ok := sm.Get(fmt.Sprintf("key%d", j)); ok {
                    fmt.Printf("Reader %d: key%d = %d\n", id, j, val)
                }
                time.Sleep(time.Millisecond * 20)
            }
        }(i)
    }
    
    time.Sleep(time.Second)
}
```

### 2.4 Once - Однократное выполнение

```go
package main

import (
    "fmt"
    "sync"
)

type Singleton struct {
    data string
}

var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{data: "initialized"}
        fmt.Println("Singleton created")
    })
    return instance
}

func main() {
    var wg sync.WaitGroup
    
    // Запускаем много горутин
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            instance := GetInstance()
            fmt.Printf("Goroutine %d got instance: %s\n", id, instance.data)
        }(i)
    }
    
    wg.Wait()
}
```

---

## 3. Channels - Каналы

### 3.1 Базовые каналы

```go
package main

import "fmt"

func main() {
    // Создание канала
    ch := make(chan int)
    
    // Отправка в горутине
    go func() {
        ch <- 42
    }()
    
    // Получение
    value := <-ch
    fmt.Println(value) // 42
}
```

### 3.2 Буферизованные каналы

```go
package main

import "fmt"

func main() {
    // Буферизованный канал
    ch := make(chan int, 2)
    
    // Отправка не блокируется пока буфер не полон
    ch <- 1
    ch <- 2
    
    // Третья отправка заблокируется
    go func() {
        ch <- 3
        fmt.Println("Sent 3")
    }()
    
    fmt.Println(<-ch) // 1
    fmt.Println(<-ch) // 2
    fmt.Println(<-ch) // 3
}
```

### 3.3 Направления каналов

```go
package main

import "fmt"

// Только отправка
func sender(ch chan<- int) {
    ch <- 42
    close(ch)
}

// Только получение
func receiver(ch <-chan int) {
    for value := range ch {
        fmt.Println("Received:", value)
    }
}

func main() {
    ch := make(chan int)
    go sender(ch)
    receiver(ch)
}
```

### 3.4 Select - Мультиплексирование

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        time.Sleep(time.Second)
        ch1 <- "from ch1"
    }()
    
    go func() {
        time.Sleep(time.Second * 2)
        ch2 <- "from ch2"
    }()
    
    for i := 0; i < 2; i++ {
        select {
        case msg1 := <-ch1:
            fmt.Println(msg1)
        case msg2 := <-ch2:
            fmt.Println(msg2)
        case <-time.After(time.Second * 3):
            fmt.Println("timeout")
        }
    }
}
```

---

## 4. Основные паттерны многопоточности

### 4.1 Worker Pool

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func worker(id int, jobs <-chan int, results chan<- int) {
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, job)
        time.Sleep(time.Second) // Имитация работы
        results <- job * 2
    }
}

func main() {
    const numWorkers = 3
    const numJobs = 10
    
    jobs := make(chan int, numJobs)
    results := make(chan int, numJobs)
    
    // Запуск воркеров
    var wg sync.WaitGroup
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            worker(id, jobs, results)
        }(i)
    }
    
    // Отправка заданий
    go func() {
        for j := 1; j <= numJobs; j++ {
            jobs <- j
        }
        close(jobs)
    }()
    
    // Закрытие results после завершения воркеров
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Получение результатов
    for result := range results {
        fmt.Printf("Result: %d\n", result)
    }
}
```

### 4.2 Fan-out/Fan-in

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

// Fan-out: распределение работы
func fanOut(input <-chan int, workers ...chan<- int) {
    defer func() {
        for _, worker := range workers {
            close(worker)
        }
    }()
    
    for data := range input {
        for _, worker := range workers {
            worker <- data
        }
    }
}

// Fan-in: сбор результатов
func fanIn(inputs ...<-chan int) <-chan int {
    output := make(chan int)
    var wg sync.WaitGroup
    
    for _, input := range inputs {
        wg.Add(1)
        go func(ch <-chan int) {
            defer wg.Done()
            for data := range ch {
                output <- data * 2
            }
        }(input)
    }
    
    go func() {
        wg.Wait()
        close(output)
    }()
    
    return output
}

func main() {
    input := make(chan int)
    
    // Создаем воркеров
    worker1 := make(chan int)
    worker2 := make(chan int)
    worker3 := make(chan int)
    
    // Fan-out
    go fanOut(input, worker1, worker2, worker3)
    
    // Fan-in
    output := fanIn(worker1, worker2, worker3)
    
    // Отправляем данные
    go func() {
        for i := 1; i <= 5; i++ {
            input <- i
        }
        close(input)
    }()
    
    // Получаем результаты
    for result := range output {
        fmt.Printf("Result: %d\n", result)
    }
}
```

### 4.3 Pipeline

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func stage1(input <-chan int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for n := range input {
            time.Sleep(time.Millisecond * 100) // Имитация работы
            output <- n * 2
        }
    }()
    return output
}

func stage2(input <-chan int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for n := range input {
            time.Sleep(time.Millisecond * 100)
            output <- n + 1
        }
    }()
    return output
}

func stage3(input <-chan int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for n := range input {
            time.Sleep(time.Millisecond * 100)
            output <- n * n
        }
    }()
    return output
}

func main() {
    input := make(chan int)
    
    // Создаем pipeline
    stage1Output := stage1(input)
    stage2Output := stage2(stage1Output)
    stage3Output := stage3(stage2Output)
    
    // Отправляем данные
    go func() {
        defer close(input)
        for i := 1; i <= 5; i++ {
            input <- i
        }
    }()
    
    // Получаем результаты
    for result := range stage3Output {
        fmt.Printf("Final result: %d\n", result)
    }
}
```

### 4.4 Rate Limiting

```go
package main

import (
    "fmt"
    "time"
)

type RateLimiter struct {
    tokens chan struct{}
    ticker *time.Ticker
}

func NewRateLimiter(rate int, burst int) *RateLimiter {
    rl := &RateLimiter{
        tokens: make(chan struct{}, burst),
        ticker: time.NewTicker(time.Second / time.Duration(rate)),
    }
    
    // Заполняем буфер
    for i := 0; i < burst; i++ {
        rl.tokens <- struct{}{}
    }
    
    // Пополняем токены
    go func() {
        for range rl.ticker.C {
            select {
            case rl.tokens <- struct{}{}:
            default:
                // Буфер полон
            }
        }
    }()
    
    return rl
}

func (rl *RateLimiter) Allow() bool {
    select {
    case <-rl.tokens:
        return true
    default:
        return false
    }
}

func (rl *RateLimiter) Stop() {
    rl.ticker.Stop()
}

func main() {
    limiter := NewRateLimiter(2, 5) // 2 запроса в секунду, буфер 5
    defer limiter.Stop()
    
    for i := 0; i < 10; i++ {
        if limiter.Allow() {
            fmt.Printf("Request %d: Allowed\n", i+1)
        } else {
            fmt.Printf("Request %d: Rate limited\n", i+1)
        }
        time.Sleep(time.Millisecond * 200)
    }
}
```

---

## 5. Практические примеры задач

### Задача 1: Web Crawler

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Crawler struct {
    visited map[string]bool
    mu      sync.RWMutex
    wg      sync.WaitGroup
}

func NewCrawler() *Crawler {
    return &Crawler{
        visited: make(map[string]bool),
    }
}

func (c *Crawler) crawl(url string, depth int) {
    defer c.wg.Done()
    
    if depth <= 0 {
        return
    }
    
    // Проверяем, не посещали ли уже
    c.mu.RLock()
    if c.visited[url] {
        c.mu.RUnlock()
        return
    }
    c.mu.RUnlock()
    
    // Отмечаем как посещенный
    c.mu.Lock()
    c.visited[url] = true
    c.mu.Unlock()
    
    fmt.Printf("Crawling %s (depth %d)\n", url, depth)
    
    // Имитация загрузки страницы
    time.Sleep(time.Millisecond * 100)
    
    // Имитация получения ссылок
    links := []string{
        url + "/page1",
        url + "/page2",
        url + "/page3",
    }
    
    // Рекурсивно обходим ссылки
    for _, link := range links {
        c.wg.Add(1)
        go c.crawl(link, depth-1)
    }
}

func main() {
    crawler := NewCrawler()
    crawler.wg.Add(1)
    crawler.crawl("https://example.com", 2)
    crawler.wg.Wait()
    
    fmt.Printf("Total pages visited: %d\n", len(crawler.visited))
}
```

### Задача 2: Producer-Consumer с приоритетами

```go
package main

import (
    "container/heap"
    "fmt"
    "sync"
    "time"
)

type Task struct {
    ID       int
    Priority int
    Data     string
}

type PriorityQueue []*Task

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
    return pq[i].Priority > pq[j].Priority // Больший приоритет = выше в очереди
}

func (pq PriorityQueue) Swap(i, j int) {
    pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
    *pq = append(*pq, x.(*Task))
}

func (pq *PriorityQueue) Pop() interface{} {
    old := *pq
    n := len(old)
    item := old[n-1]
    *pq = old[0 : n-1]
    return item
}

type TaskProcessor struct {
    queue    PriorityQueue
    mu       sync.Mutex
    cond     *sync.Cond
    workers  int
    wg       sync.WaitGroup
}

func NewTaskProcessor(workers int) *TaskProcessor {
    tp := &TaskProcessor{
        workers: workers,
    }
    tp.cond = sync.NewCond(&tp.mu)
    heap.Init(&tp.queue)
    return tp
}

func (tp *TaskProcessor) AddTask(task *Task) {
    tp.mu.Lock()
    defer tp.mu.Unlock()
    
    heap.Push(&tp.queue, task)
    tp.cond.Signal()
}

func (tp *TaskProcessor) Start() {
    for i := 0; i < tp.workers; i++ {
        tp.wg.Add(1)
        go tp.worker(i)
    }
}

func (tp *TaskProcessor) worker(id int) {
    defer tp.wg.Done()
    
    for {
        tp.mu.Lock()
        for tp.queue.Len() == 0 {
            tp.cond.Wait()
        }
        
        task := heap.Pop(&tp.queue).(*Task)
        tp.mu.Unlock()
        
        if task == nil {
            break
        }
        
        fmt.Printf("Worker %d processing task %d (priority %d): %s\n", 
            id, task.ID, task.Priority, task.Data)
        time.Sleep(time.Millisecond * 100)
    }
}

func (tp *TaskProcessor) Stop() {
    tp.mu.Lock()
    defer tp.mu.Unlock()
    
    for i := 0; i < tp.workers; i++ {
        heap.Push(&tp.queue, (*Task)(nil))
    }
    tp.cond.Broadcast()
    tp.wg.Wait()
}

func main() {
    processor := NewTaskProcessor(3)
    processor.Start()
    
    // Добавляем задачи с разными приоритетами
    tasks := []*Task{
        {ID: 1, Priority: 1, Data: "Low priority task"},
        {ID: 2, Priority: 3, Data: "High priority task"},
        {ID: 3, Priority: 2, Data: "Medium priority task"},
        {ID: 4, Priority: 5, Data: "Critical task"},
        {ID: 5, Priority: 1, Data: "Another low priority task"},
    }
    
    for _, task := range tasks {
        processor.AddTask(task)
        time.Sleep(time.Millisecond * 50)
    }
    
    time.Sleep(time.Second * 2)
    processor.Stop()
}
```

---

## 6. Стратегия решения задач на интервью

### Пошаговый подход:

1. **Понимание задачи (5-10 минут)**
   - Задайте уточняющие вопросы
   - Определите требования к производительности
   - Понять ограничения и edge cases

2. **Проектирование (10-15 минут)**
   - Выберите подходящие примитивы (goroutines, channels, sync)
   - Определите архитектуру (worker pool, pipeline, etc.)
   - Подумайте о синхронизации и race conditions

3. **Реализация (30-40 минут)**
   - Начните с простой версии
   - Добавляйте сложность постепенно
   - Тестируйте логику мысленно

4. **Тестирование и оптимизация (5-10 минут)**
   - Проверьте edge cases
   - Убедитесь в отсутствии deadlocks
   - Оптимизируйте при необходимости

### Типичные вопросы для уточнения:

- "Сколько горутин должно работать одновременно?"
- "Нужна ли обработка ошибок?"
- "Какие требования к производительности?"
- "Нужно ли сохранять порядок результатов?"
- "Что делать при превышении лимитов?"

### Частые ошибки:

1. **Race conditions** - забыли синхронизацию
2. **Deadlocks** - неправильный порядок блокировок
3. **Goroutine leaks** - забыли закрыть каналы
4. **Неправильное использование WaitGroup** - Add/Done не сбалансированы

### Шаблон решения:

```go
package main

import (
    "fmt"
    "sync"
)

func main() {
    // 1. Создаем необходимые каналы и структуры
    var wg sync.WaitGroup
    
    // 2. Запускаем горутины
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            // Логика воркера
        }(i)
    }
    
    // 3. Ждем завершения
    wg.Wait()
    
    // 4. Обрабатываем результаты
}
```

---

## 7. Полезные ресурсы для быстрого поиска

### Документация:
- `go doc sync` - документация по sync пакету
- `go doc runtime` - информация о runtime
- `go doc context` - контексты для отмены операций

### Частые паттерны:
- **Worker Pool** - для ограничения количества горутин
- **Pipeline** - для последовательной обработки данных
- **Fan-out/Fan-in** - для параллельной обработки
- **Rate Limiting** - для ограничения скорости запросов
- **Circuit Breaker** - для обработки ошибок

### Ключевые принципы:
1. **"Don't communicate by sharing memory; share memory by communicating"**
2. **Всегда закрывайте каналы отправителем**
3. **Используйте context для отмены операций**
4. **Проверяйте на race conditions с `go run -race`**

---

Этот материал покрывает все основные аспекты многопоточности в Go, которые могут потребоваться на интервью. Практикуйтесь с примерами, и вы будете готовы к решению любых задач на многопоточность!
