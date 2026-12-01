package youtube

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/JasonPKnoll/utanabi/internal/common/fault"
	"github.com/JasonPKnoll/utanabi/internal/common/jtext"
)

// Linked is the song a pasted YouTube link is of, as best its video says: the song's title and artist, read from the
// video's title and channel, to search lyrics with, and the video's length when it's known (0 when not), to pick the
// lyrics that fit it.
type Linked struct {
	VideoID    string `json:"videoId"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	DurationMS int64  `json:"durationMs"`
}

var errNoVideo = fault.Invalid("link", "is to a video YouTube can't find")

// FromLink reads the song a YouTube or YouTube Music link is of. With an API key it also knows the video's length;
// without one, or when the key can't be used, YouTube's oEmbed says the title and channel.
func (f *Finder) FromLink(ctx context.Context, link string) (Linked, error) {
	id, err := ParseLink(link)
	if err != nil {
		return Linked{}, err
	}
	video, err := f.lookUp(ctx, id)
	if errors.Is(err, fault.ErrNotFound) {
		return Linked{}, errNoVideo
	}
	if err != nil {
		return Linked{}, err
	}
	title, artist := songOf(video.Title, video.Channel)
	return Linked{VideoID: id, Title: title, Artist: artist, DurationMS: video.DurationMS}, nil
}

func (f *Finder) lookUp(ctx context.Context, id string) (Video, error) {
	key, from, err := f.key(ctx)
	if err != nil {
		return Video{}, err
	}
	if from != "" {
		video, err := f.search.Video(ctx, key, id)
		switch {
		case err == nil, errors.Is(err, fault.ErrNotFound):
			return video, err
		case errors.Is(err, ErrQuota), errors.Is(err, ErrKeyRejected), errors.Is(err, ErrAPIOff):
		default:
			return Video{}, err
		}
	}
	return f.search.Title(ctx, id)
}

var (
	// quoted is a title in Japanese quotes, as music videos write it: YOASOBI「夜に駆ける」Official Music Video.
	quoted = regexp.MustCompile(`^(.*?)[「『](.+?)[」』]`)
	// bracketed is a part in brackets, which is about the video rather than the song: (Official Music Video), [MV],
	// 【公式】.
	bracketed = regexp.MustCompile(`\s*[(\[（【〔][^)\]）】〕]*[)\]）】〕]\s*`)
	// noise are words about the video, after the brackets are gone: MV, Official Video, Lyric Video.
	noise = regexp.MustCompile(`(?i)\s*\b(official\s+)?(music\s+video|lyric\s+video|video|mv|pv|audio|lyrics?)\b\s*$`)
	// channelNoise is what a channel adds to its artist's name: Fujii Kaze - Topic, YOASOBIofficial, 公式チャンネル.
	channelNoise = regexp.MustCompile(`(?i)\s*(-\s*topic|vevo|official(\s+(youtube\s+)?channel)?|公式(チャンネル)?|` +
		`チャンネル|channel)\s*$`)
)

// songOf reads a song's title and artist from a video's title and channel. A title in Japanese quotes is the song,
// with the artist before it. Otherwise a title split by " - " or " / " is the artist and the song, on whichever side
// isn't the channel's name: "Artist - Song" and "Song / Artist" when it can't tell. Anything else is the song, by the
// channel's artist.
func songOf(videoTitle, channel string) (title, artist string) {
	artist = strings.TrimSpace(channelNoise.ReplaceAllString(strings.TrimSpace(channel), ""))
	t := strings.TrimSpace(videoTitle)
	if m := quoted.FindStringSubmatch(t); m != nil {
		if before := clean(m[1]); before != "" {
			artist = before
		}
		return clean(m[2]), artist
	}
	t = clean(t)
	for _, sep := range []string{" - ", " – ", " / ", " ／ "} {
		left, right, ok := strings.Cut(t, sep)
		if !ok {
			continue
		}
		left, right = clean(left), clean(right)
		switch {
		case sameName(right, artist):
			return left, right
		case sameName(left, artist):
			return right, left
		case sep == " / " || sep == " ／ ":
			return left, right
		}
		return right, left
	}
	return t, artist
}

func clean(s string) string {
	s = bracketed.ReplaceAllString(s, " ")
	for {
		trimmed := strings.TrimSpace(noise.ReplaceAllString(s, ""))
		if trimmed == strings.TrimSpace(s) {
			break
		}
		s = trimmed
	}
	return strings.Trim(strings.TrimSpace(s), "-–/／|")
}

// sameName reports whether two names are the same artist, ignoring case, width, and spaces.
func sameName(a, b string) bool {
	fa, fb := jtext.Plain(a), jtext.Plain(b)
	return fa != "" && fb != "" && (strings.Contains(fa, fb) || strings.Contains(fb, fa))
}
