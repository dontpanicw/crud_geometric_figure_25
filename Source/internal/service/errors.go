package service

import "fmt"

type HTTPError struct {
	Status  int
	Message string
}

func (e HTTPError) Error() string {
	return e.Message
}

func badRequest(format string, args ...any) HTTPError {
	return HTTPError{Status: 400, Message: fmt.Sprintf(format, args...)}
}

func forbidden() HTTPError {
	return HTTPError{Status: 403, Message: "Недостаточно прав для выполнения операции."}
}

func notFound(entity string) HTTPError {
	return HTTPError{Status: 404, Message: entity + " не найден."}
}

func conflict(message string) HTTPError {
	return HTTPError{Status: 409, Message: message}
}
