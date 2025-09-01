package main

import (
	"context"
	"fmt"
	"time"
)

type Request struct{
	ID int
	data string
}

type Response struct{
	data string
}



func processWorker(ctx context.Context, input <- chan *Request, output chan<- *Response){
	select{
	case <- ctx.Done():
		return 
	case work, ok := <- input:
		if !ok{
			fmt.Print("channel is closed")
			return 
		}
		res := work.data+"s"
		output <- &Response{
			data: res,
		}	
		
	}
}

func main(){
	ctx, cancel := context.WithTimeout(context.Background(), 15 * time.Second)
	defer cancel()

	input := make(chan *Request, 10)
	output := make(chan *Request, 10)

	go processWorker(ctx context.Context, input <-chan *Request, output chan<- *Response)
}