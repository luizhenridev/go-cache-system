package cache

type Cache interface {
	Get(key string) (value interface{}, found bool)

	Put(key string, value interface{})

	Delete(key string) bool

	Clear()

	Size() int

	Capacity() int

	HitRate() float64
}
