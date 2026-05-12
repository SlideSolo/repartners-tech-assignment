package packs

type PackSizeRepository interface {
	Get() []PackSize
	Replace(sizes []PackSize) error
}
