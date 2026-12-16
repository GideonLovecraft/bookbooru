package ao3

import "testing"

const tagPageFixture = `<html><body>
<div class="tag home profile">
  <div class="primary header module"><h2 class="heading">Harry Potter - J. K. Rowling</h2></div>
  <p>This tag belongs to the Fandom Category. It's a canonical tag.</p>
  <div class="parent fandom listbox group">
    <h3 class="heading">Parent tags (more general):</h3>
    <ul class="tags commas index group">
      <li><a class="tag" href="/tags/Books%20*a*%20Literature">Books &amp; Literature</a></li>
      <li><a class="tag" href="/tags/Movies">Movies</a></li>
    </ul>
  </div>
  <div class="synonym listbox group">
    <h3 class="heading">Tags with the same meaning:</h3>
    <ul class="tags commas index group">
      <li><a class="tag" href="/tags/J*d*K*d*">J.K.</a></li>
      <li><a class="tag" href="/tags/Harry%20Potter">Harry Potter</a></li>
    </ul>
  </div>
  <div class="meta listbox group">
    <h3 class="heading">Metatags:</h3>
    <ul class="tags tree index">
      <li><a class="tag" href="/tags/Books">Books</a>
        <ul><li><a class="tag" href="/tags/Nested">Nested</a></li></ul>
      </li>
    </ul>
  </div>
</div>
</body></html>`

func TestParseTagPage(t *testing.T) {
	p, err := ParseTagPage([]byte(tagPageFixture))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Harry Potter - J. K. Rowling" || p.Category != "Fandom" {
		t.Fatalf("name=%q category=%q", p.Name, p.Category)
	}
	if len(p.Parents) != 2 || p.Parents[0] != "Books & Literature" {
		t.Fatalf("parents=%v", p.Parents)
	}
	if len(p.Synonyms) != 2 || p.Synonyms[0] != "J.K." {
		t.Fatalf("synonyms=%v", p.Synonyms)
	}
	if len(p.MetaTags) != 1 || p.MetaTags[0] != "Books" {
		t.Fatalf("metatags=%v (nested tags must not be direct)", p.MetaTags)
	}
}

func TestTagURL(t *testing.T) {
	got := TagURL("Harry Potter - J. K. Rowling")
	want := "https://archiveofourown.org/tags/Harry%20Potter%20-%20J*d*%20K*d*%20Rowling"
	if got != want {
		t.Fatalf("tag URL = %q, want %q", got, want)
	}
	if got := TagURL("A/B & C"); got != "https://archiveofourown.org/tags/A*s*B%20*a*%20C" {
		t.Fatalf("tag URL escaping = %q", got)
	}
}
