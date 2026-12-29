package model

// ReactionIcon is a reaction to a message, as Zalo writes it.
type ReactionIcon string

const (
	ReactionHeart       ReactionIcon = "/-heart"
	ReactionLike        ReactionIcon = "/-strong"
	ReactionHaha        ReactionIcon = ":>"
	ReactionWow         ReactionIcon = ":o"
	ReactionCry         ReactionIcon = ":-(("
	ReactionAngry       ReactionIcon = ":-h"
	ReactionKiss        ReactionIcon = ":-*"
	ReactionTearsOfJoy  ReactionIcon = ":')"
	ReactionShit        ReactionIcon = "/-shit"
	ReactionRose        ReactionIcon = "/-rose"
	ReactionBrokenHeart ReactionIcon = "/-break"
	ReactionDislike     ReactionIcon = "/-weak"
	ReactionLove        ReactionIcon = ";xx"
	ReactionConfused    ReactionIcon = ";-/"
	ReactionWink        ReactionIcon = ";-)"
	ReactionFade        ReactionIcon = "/-fade"
	ReactionSun         ReactionIcon = "/-li"
	ReactionBirthday    ReactionIcon = "/-bd"
	ReactionBomb        ReactionIcon = "/-bome"
	ReactionOK          ReactionIcon = "/-ok"
	ReactionPeace       ReactionIcon = "/-v"
	ReactionThanks      ReactionIcon = "/-thanks"
	ReactionPunch       ReactionIcon = "/-punch"
	ReactionShare       ReactionIcon = "/-share"
	ReactionPray        ReactionIcon = "_()_"
	ReactionNo          ReactionIcon = "/-no"
	ReactionBad         ReactionIcon = "/-bad"
	ReactionLoveYou     ReactionIcon = "/-loveu"
	ReactionSad         ReactionIcon = "--b"
	ReactionVerySad     ReactionIcon = ":(("
	ReactionCool        ReactionIcon = "x-)"
	ReactionNerd        ReactionIcon = "8-)"
	ReactionBigSmile    ReactionIcon = ";-d"
	ReactionSunglasses  ReactionIcon = "b-)"
	ReactionNeutral     ReactionIcon = ":--|"
	ReactionSadFace     ReactionIcon = "p-("
	ReactionBye         ReactionIcon = ":-bye"
	ReactionSleepy      ReactionIcon = "|-)"
	ReactionWipe        ReactionIcon = ":wipe"
	ReactionDig         ReactionIcon = ":-dig"
	ReactionAnguish     ReactionIcon = "&-("
	ReactionHandclap    ReactionIcon = ":handclap"
	ReactionAngryFace   ReactionIcon = ">-|"
	ReactionFChair      ReactionIcon = ":-f"
	ReactionLChair      ReactionIcon = ":-l"
	ReactionRChair      ReactionIcon = ":-r"
	ReactionSilent      ReactionIcon = ";-x"
	ReactionSurprise    ReactionIcon = ":-o"
	ReactionEmbarrassed ReactionIcon = ";-s"
	ReactionAfraid      ReactionIcon = ";-a"
	ReactionSad2        ReactionIcon = ":-<"
	ReactionBigLaugh    ReactionIcon = ":))"
	ReactionRich        ReactionIcon = "$-)"
	ReactionBeer        ReactionIcon = "/-beer"
	// ReactionNone takes our reactions back.
	ReactionNone ReactionIcon = ""
)

// reactionTypes are the numbers that Zalo wants along with an icon.
var reactionTypes = map[ReactionIcon]int{
	ReactionHeart:       5,
	ReactionLike:        3,
	ReactionHaha:        0,
	ReactionWow:         32,
	ReactionCry:         2,
	ReactionAngry:       20,
	ReactionKiss:        8,
	ReactionTearsOfJoy:  7,
	ReactionShit:        66,
	ReactionRose:        120,
	ReactionBrokenHeart: 65,
	ReactionDislike:     4,
	ReactionLove:        29,
	ReactionConfused:    51,
	ReactionWink:        45,
	ReactionFade:        121,
	ReactionSun:         67,
	ReactionBirthday:    126,
	ReactionBomb:        127,
	ReactionOK:          68,
	ReactionPeace:       69,
	ReactionThanks:      70,
	ReactionPunch:       71,
	ReactionShare:       72,
	ReactionPray:        73,
	ReactionNo:          131,
	ReactionBad:         132,
	ReactionLoveYou:     133,
	ReactionSad:         1,
	ReactionVerySad:     16,
	ReactionCool:        21,
	ReactionNerd:        22,
	ReactionBigSmile:    23,
	ReactionSunglasses:  26,
	ReactionNeutral:     30,
	ReactionSadFace:     35,
	ReactionBye:         36,
	ReactionSleepy:      38,
	ReactionWipe:        39,
	ReactionDig:         42,
	ReactionAnguish:     44,
	ReactionHandclap:    46,
	ReactionAngryFace:   47,
	ReactionFChair:      48,
	ReactionLChair:      49,
	ReactionRChair:      50,
	ReactionSilent:      52,
	ReactionSurprise:    53,
	ReactionEmbarrassed: 54,
	ReactionAfraid:      60,
	ReactionSad2:        61,
	ReactionBigLaugh:    62,
	ReactionRich:        63,
	ReactionBeer:        99,
}

// Type returns the number that belongs to the icon, or -1.
func (r ReactionIcon) Type() int {
	if number, ok := reactionTypes[r]; ok {
		return number
	}
	return -1
}
