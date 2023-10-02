package orm

type MapperOption struct {
	autobinding bool
}

func NewMapperOption() MapperOption {
	return MapperOption{
		autobinding: true,
	}
}

func (m MapperOption) SetDisableBinding() MapperOption {
	m.autobinding = false
	return m
}
