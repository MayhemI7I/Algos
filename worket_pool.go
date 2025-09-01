package main

import( "time"
"fmt"
"context"
)


const (
	workerLimit = 3
	numTasks = 10
)
type Task struct {
	ID       int
	filename string
}

func process(task *Task) string {
	time.Sleep(1 * time.Second)
	time.Now().UTC().Format(layout string)
	return fmt.Sprintf("Выполняется Задача: \"%s\" ID задачи: \"%d\"", task.filename, task.ID)
}

func runWorker(ctx context.Context,taskChan <- chan *Task, resutlch chan <- string ){
	select {
    case <- ctx.Done():
		return
	default:	
	}

	for task := range taskChan{
		resutlch <- process(task)
	}
}

func m(){

}