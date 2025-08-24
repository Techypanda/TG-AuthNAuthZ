package iapi

type IAPI interface {
	Serve() error
	Close()
}
