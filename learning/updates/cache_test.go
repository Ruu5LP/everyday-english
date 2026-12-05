package updates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSnapshotRejectsPartiallyDecodedCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if cached, err := loadSnapshot(path); err != nil || len(cached.Articles) != 0 {
		t.Fatalf("missing cache: %#v, %v", cached, err)
	}
	if err := os.WriteFile(path, []byte(`{"articles":[{"title":"partially loaded"}],"japanese_videos":42}`), 0600); err != nil {
		t.Fatal(err)
	}
	if cached, err := loadSnapshot(path); err == nil || len(cached.Articles) != 0 {
		t.Fatalf("invalid cache produced partial results: %#v, %v", cached, err)
	}
	if err := os.WriteFile(path, []byte(`{"articles":[{"title":"valid"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if cached, err := loadSnapshot(path); err != nil || len(cached.Articles) != 1 || cached.Articles[0].Title != "valid" {
		t.Fatalf("valid cache: %#v, %v", cached, err)
	}
}

func TestLoadSnapshotKeepsExistingContentFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	previous := `{"articles":[{"title":"article"}],"japanese_videos":[{"title":"japanese"}],"english_videos":[{"title":"english"}],"hapa_audio":[{"title":"hapa"}],"bbc_audio":[{"title":"bbc"}]}`
	if err := os.WriteFile(path, []byte(previous), 0600); err != nil {
		t.Fatal(err)
	}
	cached, err := loadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cached.Articles) != 1 || cached.Articles[0].Title != "article" ||
		len(cached.JapaneseVideos) != 1 || cached.JapaneseVideos[0].Title != "japanese" ||
		len(cached.EnglishVideos) != 1 || cached.EnglishVideos[0].Title != "english" ||
		len(cached.HapaAudio) != 1 || cached.HapaAudio[0].Title != "hapa" ||
		len(cached.BBCAudio) != 1 || cached.BBCAudio[0].Title != "bbc" {
		t.Fatalf("existing cache content changed: %#v", cached)
	}
}
