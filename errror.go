package main

type Err struct{
	text string

}

func (e *Err) Error() string{
	return  e.text
}

