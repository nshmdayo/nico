package rss

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParse(t *testing.T) {
	// Sample RSS feed
	rssContent := `<?xml version="1.0" encoding="UTF-8" ?>
<rss version="2.0">
<channel>
 <title>RSS Title</title>
 <description>This is an example of an RSS feed</description>
 <link>http://www.example.com/main.html</link>
 <item>
  <title>Item Title</title>
  <link>http://www.example.com/blog/post/1</link>
  <description>Item Description</description>
 </item>
</channel>
</rss>`

	// Create a local server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprintln(w, rssContent)
	}))
	defer server.Close()

	// Call Parse with the server URL
	feed, err := Parse(server.URL)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify the feed content
	if feed.Title != "RSS Title" {
		t.Errorf("expected title 'RSS Title', got '%s'", feed.Title)
	}
	if len(feed.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(feed.Items))
	}
	if feed.Items[0].Title != "Item Title" {
		t.Errorf("expected item title 'Item Title', got '%s'", feed.Items[0].Title)
	}
}
