package kidlists

import (
	"os"
	"testing"
)

func TestKidlists(t *testing.T) {
	os.Chdir("../..")
	LoadDataFromFile()
	Kidlists[0].AppendLine(TKidParameters{Filename: "test.mp3", Start: 33, End: 44, Speed: 124})
	TraceLists()
	SaveDataToFile()
}
