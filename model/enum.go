package model

// ThreadType says whether a chat is with one person or a group.
type ThreadType int

const (
	ThreadUser  ThreadType = 0
	ThreadGroup ThreadType = 1
)

// AvatarSize is the width of profile pictures in answers. 0 means AvatarSmall.
type AvatarSize int

const (
	AvatarSmall  AvatarSize = 120
	AvatarMedium AvatarSize = 160
	AvatarLarge  AvatarSize = 240
)

// Gender as Zalo stores it.
type Gender int

const (
	GenderMale   Gender = 0
	GenderFemale Gender = 1
)
