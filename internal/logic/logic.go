package logic

type Logic interface {
	Encode(string) (string, error)
	Decode(string) (string, error)
}

var _ Logic = (*logicImpl)(nil)

type logicImpl struct {
}

type Deps struct {
}

func New(deps Deps) Logic {
	return &logicImpl{}
}
