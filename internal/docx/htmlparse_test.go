package docx

import "testing"

func TestHTMLToBlocks(t *testing.T) {
	html := `<p>Hello <b>world</b></p><ul><li>A</li><li>B</li></ul><h2>Title</h2>`
	blocks := htmlToBlocks(html)
	if len(blocks) != 4 {
		t.Fatalf("blocks = %d, want 4: %+v", len(blocks), blocks)
	}
	if blocks[0].runs[0].text != "Hello " || !blocks[0].runs[1].style.bold || blocks[0].runs[1].text != "world" {
		t.Fatalf("paragraph runs = %+v", blocks[0].runs)
	}
	if blocks[1].kind != "li" || blocks[2].kind != "li" || blocks[2].runs[0].text != "B" {
		t.Fatalf("list blocks = %+v", blocks[1:3])
	}
	if !blocks[3].runs[0].style.bold || blocks[3].runs[0].style.size != 28 {
		t.Fatalf("heading style = %+v", blocks[3].runs[0].style)
	}
}

func TestHTMLToBlocksColorAndInline(t *testing.T) {
	blocks := htmlToBlocks(`<p><span style="color: rgb(192, 0, 0)">红</span><span style="background-color:#fff">底</span></p>`)
	if len(blocks) != 1 {
		t.Fatalf("blocks = %d", len(blocks))
	}
	if blocks[0].runs[0].style.color != "C00000" {
		t.Fatalf("color = %q", blocks[0].runs[0].style.color)
	}
	if blocks[0].runs[1].style.color != "" {
		t.Fatalf("background color must not be used: %+v", blocks[0].runs[1].style)
	}

	inline := htmlToInlineRuns(`<p>one</p><p>two</p>`)
	if len(inline) == 0 || inline[0].text != "one\ntwo" {
		t.Fatalf("inline = %+v", inline)
	}
}

func TestHTMLToBlocksEmpty(t *testing.T) {
	if blocks := htmlToBlocks("   "); blocks != nil {
		t.Fatalf("blocks = %+v, want nil", blocks)
	}
	if text := htmlToText(`<p>Hello <b>world</b></p>`); text != "Hello world" {
		t.Fatalf("text = %q", text)
	}
}
