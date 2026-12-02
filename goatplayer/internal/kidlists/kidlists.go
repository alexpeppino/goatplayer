package kidlists

import (
	"bufio"
	"fmt"
	"goatplayer/internal/K"
	"goatplayer/internal/small/utils"
	"goatplayer/internal/table"
	"goatplayer/internal/trace"
	"os"
	"strings"
)

var (
	Kidlists   []*TKidlist
	Listnames  []string
	Keys       *table.TKeys
	MpLists    map[string]*TKidlist
	ActiveList string
	t          string
)

const (
	TMP_LIST    = "__TMP__"
	PLAYER_LIST = "__PLAYER__"
)

func init() {
	MpLists = make(map[string]*TKidlist)
	t = "kidlist"
}

type TKidlist struct {
	Name  string
	Lines []TKidParameters
}

type TKidParameters struct {
	// Track fields
	Filename string
	Start    uint32
	End      uint32
	Speed    uint16
}

// Reads the kidlists from the file.
func LoadDataFromFile() bool {
	trace.Println(t, "load data from file")
	Reset()
	trace.Println("open file", K.FILE_KIDLISTS)
	fd, err := os.Open(K.FILE_KIDLISTS)
	if err != nil {
		trace.Println(err)
		return false
	}
	defer fd.Close()
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		// trace.Println("fields", fields)
		listname := fields[0]
		if _, ok := MpLists[listname]; !ok {
			// trace.Println("new list:", listname)
			newlist := TKidlist{Name: listname}
			Kidlists = append(Kidlists, &newlist)
			MpLists[listname] = &newlist
		}
		list := MpLists[listname]
		list.AppendLine(TKidParameters{
			fields[1],
			utils.Str2uint32(fields[2]),
			utils.Str2uint32(fields[3]),
			utils.Str2uint(fields[4])})
	}
	scanner.Err()
	return true
}

// Writes the kidlists to the file.
func SaveDataToFile() bool {
	// Updates the activepl tmplist
	// DeleteList(PFLISTS_TMP)
	// DeleteList(PFLISTS_PLAYER)

	// if !playerGoat.isEmpty {
	// 	for i := range Keys.Sl {
	// 		k := &Keys.Sl[i]
	// 		AppendLine(&Kidline{PLAYER_LIST, uint16(i), k.Value, 0, 0, 0})
	// 	}
	// }

	fd, _ := os.OpenFile(K.FILE_KIDLISTS, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0664)
	defer fd.Close()

	for _, list := range Kidlists {
		for i := range list.Lines {
			line := &list.Lines[i]
			fmt.Fprintf(fd, "%s\t%s\t%d\t%d\t%d\n",
				list.Name,
				line.Filename,
				line.Start,
				line.End,
				line.Speed)
		}
	}
	return true
	// this.Read()
}

func (this *TKidlist) AppendLine(line TKidParameters) {
	this.Lines = append(this.Lines, line)
}

// SaveListFromBrowser receives the name and a TKeys reference. It creates a new TKidlist.
func SaveListFromBrowser(listname string, keys *table.TKeys) {
	trace.Println("kidlists, save list from browser:", listname)
	var theList *TKidlist
	if alreadyList, ok := MpLists[listname]; ok {
		// The list already exists, empty it
		trace.Println("- the list already exists")
		alreadyList.Lines = nil
		theList = alreadyList
	} else {
		// Create the list
		trace.Println("- create a new list")
		theList = new(TKidlist{Name: listname})
		Kidlists = append(Kidlists, theList)
		MpLists[listname] = theList
	}
	for i := range keys.Sl {
		key := &keys.Sl[i]
		theList.AppendLine(TKidParameters{Filename: key.Value})
	}
}

// // Prepares this.mapNamesN and this.listnames
// func PrepareListnames() {
// 	Listnames = nil
// 	MpLists = make(map[string]int)
// 	for _, list := range Kidlists {
// 		MpLists[list.Name]++
// 	}
// 	for name := range MpLists {
// 		Listnames = append(Listnames, name)
// 	}
// 	sort.Strings(Listnames)
// }

// func DeleteLineFromList(listname string, iTrack uint16) {
// 	_, i := GetLine(listname, iTrack)
// 	if i != -1 {
// 		Kidlists = slices.Delete(Kidlists, i, i+1)
// 		trace.Printf("line %i has been deleted", i)
// 	}
// }

// func GetLine(listname string, iTrack uint16) (*Kidline, int) {
// 	for i := range this.Sl {
// 		line := &this.Sl[i]
// 		if line.Listname == listname && line.TrackI == iTrack {
// 			// trace.ReturnAdd("line found, i: %d", i)
// 			return line, i
// 		}
// 	}
// 	// trace.ReturnAdd("line not found")
// 	return nil, -1
// }

// DeleteList deletes listname from the pflists.
// func DeleteList(listname string) {
// 	trace.Printf("sl len: %d ", len(this.Sl))
// 	list := make([]Kidline, len(this.Sl))
// 	copy(list, Kidlists)
// 	Kidlists = nil
// 	for i := range list {
// 		row := &list[i]
// 		if row.Listname != listname {
// 			 = append(this.Sl, *row)
// 		}
// 	}
// 	trace.Printf("slice len: %d ", len(this.Sl))
// }

// func AppendLine(line *Kidline) {
// 	Kidlists = append(Kidlists, *line)
// }

func Reset() {
	Kidlists = nil
	MpLists = make(map[string]*TKidlist)
	Listnames = nil
}
