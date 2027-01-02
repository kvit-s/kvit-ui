package platform

import (
	"encoding/xml"
	"strings"
	"testing"
)

// An urgent notification's toast has what Windows needs to keep it on the
// screen (the reminder scenario and a button), a sound, and the
// notification's words as they were given, whatever characters are in them.
func TestTheToastStaysAndSounds(t *testing.T) {
	type toast struct {
		Scenario string   `xml:"scenario,attr"`
		Texts    []string `xml:"visual>binding>text"`
		Audio    struct {
			Src string `xml:"src,attr"`
		} `xml:"audio"`
		Actions []struct {
			Type      string `xml:"activationType,attr"`
			Arguments string `xml:"arguments,attr"`
		} `xml:"actions>action"`
	}
	for _, c := range []struct {
		n    Notification
		want []string
	}{
		{Notification{Title: "The backup must start by 12:15", Message: "It waits for the disk."}, []string{"The backup must start by 12:15", "It waits for the disk."}},
		{Notification{Title: `A < B & "C"`, Message: "</text>\nžluťoučký 🐎"}, []string{`A < B & "C"`, "</text>\nžluťoučký 🐎"}},
		{Notification{Title: "A title alone"}, []string{"A title alone"}},
		{Notification{Title: "A control\x01character"}, []string{"A control\uFFFDcharacter"}},
	} {
		var got toast
		if err := xml.Unmarshal([]byte(toastXML(c.n, "")), &got); err != nil {
			t.Errorf("%q: %v in %s", c.n.Title, err, toastXML(c.n, ""))
			continue
		}
		if strings.Join(got.Texts, "|") != strings.Join(c.want, "|") {
			t.Errorf("the words are %q, want %q", got.Texts, c.want)
		}
		if got.Scenario != "reminder" || len(got.Actions) != 1 || got.Actions[0].Type != "system" || got.Actions[0].Arguments != "dismiss" {
			t.Errorf("%q would not stay on the screen: %+v", c.n.Title, got)
		}
		if got.Audio.Src == "" {
			t.Errorf("%q has no sound", c.n.Title)
		}
	}
}

// The toast names its picture's file by the path as it is, whatever
// characters are in it, and has no image without one.
func TestTheToastNamesItsPicture(t *testing.T) {
	type toast struct {
		Images []struct {
			Placement string `xml:"placement,attr"`
			Src       string `xml:"src,attr"`
		} `xml:"visual>binding>image"`
	}
	path := `C:\Users\Zoë & "Co" #1 100%\kvit\picture.png`
	for _, c := range []struct {
		picture string
		want    int
	}{{"", 0}, {path, 1}} {
		var got toast
		if err := xml.Unmarshal([]byte(toastXML(Notification{Title: "Corner Shop"}, c.picture)), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Images) != c.want || c.want == 1 && (got.Images[0].Src != path || got.Images[0].Placement != "appLogoOverride") {
			t.Errorf("for %q the images are %+v", c.picture, got.Images)
		}
	}
}

// A toast is withdrawn by a tag made from the notification's ID, which has
// to fit Windows' 64 characters and differ between IDs.
func TestTheToastTagFitsAndTellsIDsApart(t *testing.T) {
	long := strings.Repeat("x", 300)
	a, b := toastTag(long+"a"), toastTag(long+"b")
	if a == b || len(a) == 0 || len(a) > 64 || a != toastTag(long+"a") {
		t.Errorf("tags %q and %q", a, b)
	}
}
