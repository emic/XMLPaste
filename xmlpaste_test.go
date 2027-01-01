package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestFormatXML(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "without CDATA sections",
			in:   `<?xml version="1.0" encoding="UTF-8"?><a>  <b id="1"/> <c>text</c></a>`,
			want: `<?xml version="1.0" encoding="UTF-8"?>
<a>
    <b id="1"/>
    <c>text</c>
</a>`,
		},
		{
			name: "comparison operators in a CDATA section",
			in:   `<fmxmlsnippet type="FMObjectList"><Step enable="True" id="141" name="Set Variable"><Value><Calculation><![CDATA[Case ( $score > 0 and $score < 60 ; "C" ; $score > 80 ; "A" ; "B" )]]></Calculation></Value><Repetition><Calculation><![CDATA[1]]></Calculation></Repetition><Name>$rank</Name></Step></fmxmlsnippet>`,
			want: `<fmxmlsnippet type="FMObjectList">
    <Step enable="True" id="141" name="Set Variable">
        <Value>
            <Calculation><![CDATA[Case ( $score > 0 and $score < 60 ; "C" ; $score > 80 ; "A" ; "B" )]]></Calculation>
        </Value>
        <Repetition>
            <Calculation><![CDATA[1]]></Calculation>
        </Repetition>
        <Name>$rank</Name>
    </Step>
</fmxmlsnippet>`,
		},
		{
			name: "tags and whitespace in a CDATA section",
			in:   `<a><b><![CDATA["<svg><path d='M0 0'/> <path d='M1 1'/></svg>"]]></b></a>`,
			want: `<a>
    <b><![CDATA["<svg><path d='M0 0'/> <path d='M1 1'/></svg>"]]></b>
</a>`,
		},
		{
			name: "multiple CDATA sections",
			in:   `<a><b><![CDATA["<i>1</i>"]]></b><c><![CDATA["<i>2</i>"]]></c></a>`,
			want: `<a>
    <b><![CDATA["<i>1</i>"]]></b>
    <c><![CDATA["<i>2</i>"]]></c>
</a>`,
		},
		{
			name: "placeholder text in a CDATA section",
			in:   `<a><b><![CDATA["<!xmlpaste-cdata>"]]></b><c><![CDATA[2]]></c></a>`,
			want: `<a>
    <b><![CDATA["<!xmlpaste-cdata>"]]></b>
    <c><![CDATA[2]]></c>
</a>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want
			if runtime.GOOS == "windows" {
				want = strings.ReplaceAll(want, "\n", "\r\n")
			}
			got, err := formatXML(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestFormatXMLKeepsLineBreaksInCDATA(t *testing.T) {
	for _, lineBreak := range []string{"\r", "\n", "\r\n"} {
		cdata := "<![CDATA[\"<p>\" &" + lineBreak + "  \"</p>\" & \"<b>" + lineBreak + "  </b>\"]]>"
		got, err := formatXML("<a><b>" + cdata + "</b></a>")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "<b>"+cdata+"</b>") {
			t.Errorf("CDATA section was modified with line break %q: %q", lineBreak, got)
		}
	}
}
