package iso


type Image struct {
	Path string
	Size int64
	VolumeId string
	LogicalBlockSize int64
	TotalBlocks int64
	RootDirectory DirectoryEntry
}

type DirectoryEntry struct {
	ExtentLocation uint32
	DataLength uint32
	IsDirectory bool
}