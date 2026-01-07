package handler

type handler struct {
	use any
}

func NewHandler(use any) *handler {
	return &handler{
		use: use,
	}
}
