package app

type AppStatus struct {
	WebResourcesReady bool
	SongsReady        bool
	DatabaseReady     bool
	IsProgress        bool
	ProgressMessage   string
	ProgressKey       string
	ProgressCurrent   int
	ProgressTotal     int
	ProgressPercent   int
	LastSave          string
	Sorting           SortingOption
	SearchPattern     string
	BuildVersion      string
	ProjectionColors  ProjectionColors
}

type ProjectionColors struct {
	BackgroundColor              string
	TextColor                    string
	TitleColor                   string
	MetaColor                    string
	VerseIndicatorColor          string
	VerseIndicatorTextColor      string
	VerseIndicatorActiveColor    string
	VerseIndicatorActiveTextColor string
}

func DefaultProjectionColors() ProjectionColors {
	return ProjectionColors{
		BackgroundColor:              "#000",
		TextColor:                    "#fff",
		TitleColor:                   "#eedc8dee",
		MetaColor:                    "rgba(255, 255, 255, 0.6)",
		VerseIndicatorColor:          "rgba(255, 255, 255, 0.1)",
		VerseIndicatorTextColor:      "rgba(255, 255, 255, 0.6)",
		VerseIndicatorActiveColor:    "#eedc8d",
		VerseIndicatorActiveTextColor: "#000",
	}
}

func (c ProjectionColors) WithDefaults() ProjectionColors {
	defaults := DefaultProjectionColors()
	return ProjectionColors{
		BackgroundColor:              defaultString(c.BackgroundColor, defaults.BackgroundColor),
		TextColor:                    defaultString(c.TextColor, defaults.TextColor),
		TitleColor:                   defaultString(c.TitleColor, defaults.TitleColor),
		MetaColor:                    defaultString(c.MetaColor, defaults.MetaColor),
		VerseIndicatorColor:          defaultString(c.VerseIndicatorColor, defaults.VerseIndicatorColor),
		VerseIndicatorTextColor:      defaultString(c.VerseIndicatorTextColor, defaults.VerseIndicatorTextColor),
		VerseIndicatorActiveColor:    defaultString(c.VerseIndicatorActiveColor, defaults.VerseIndicatorActiveColor),
		VerseIndicatorActiveTextColor: defaultString(c.VerseIndicatorActiveTextColor, defaults.VerseIndicatorActiveTextColor),
	}
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

type SongFilesSources struct {
	Domain    string
	Url       string
	UrlScheme string
	Items     []FileItem
}

type FileItem struct {
	Href          string
	Title         string
	FileSize      string
	Download      string
	LocalFileName string
}

// Song represents the simplified structure of the XML document
type Song struct {
	Version    string   `xml:"version,attr"`
	Title      string   `xml:"properties>titles>title"`
	Songbook   Songbook `xml:"properties>songbooks>songbook"`
	VerseOrder string   `xml:"properties>verseOrder"`
	Authors    []Author `xml:"properties>authors>author"`
	Lyrics     Lyrics   `xml:"lyrics"`
}

type Songbook struct {
	Name  string `xml:"name,attr"`
	Entry string `xml:"entry,attr"`
}

type Author struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}

type Lyrics struct {
	Verses []Verse `xml:"verse"`
}

type Verse struct {
	Name  string `xml:"name,attr"`
	Lines string `xml:",innerxml"`
}

// SongKK represents the flat structure used by Katolický kancionál
type SongKK struct {
	Title      string `xml:"title"`
	Author     string `xml:"author"`
	HymnNumber string `xml:"hymn_number"`
	Lyrics     string `xml:"lyrics"`
}

type dtoSong struct {
	Id              int
	Entry           int
	Title           string
	Verses          string
	AuthorMusic     string
	AuthorLyric     string
	KytaraFile      string
	VarhanyFile     string
	SongbookAcronym string
}

type dtoSongHeader struct {
	Id          int
	Entry       int
	Title       string
	TitleD      string
	KytaraFile  string
	VarhanyFile string
}

type SortingOption string

const (
	Entry       SortingOption = "entry"
	Title       SortingOption = "title"
	AuthorMusic SortingOption = "authorMusic"
	AuthorLyric SortingOption = "authorLyric"
)
