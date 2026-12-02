language based on queries

-- example
sheet is browser1
at start, above the command line, appears a list to choose a fieldname
{list: all fieldnames } 
{select "album"}
# album=_
appears a list with all album values
{list: all album values } 
type "best of " with quotes and final space
# album="best of" _ 
album pattern is set to "best of"
appears a list to choose a fieldname
{list: all fieldnames except album } 
{select "artist"}
# album=best artist=_
appears a list with only the filtered artist values
{list: "david bowie", "the doors", "the who" } 
{select "david bowie"}
# album=best artist="david bowie"_
or:
{list: "david bowie", "the doors", "the who" } 
type "david " (without quotes, adding a space)
# album=best artist=david _
artist pattern is set to "david"
...
# album=best artist=david year=_
choose a year from the list
# album=best artist=david year=1960.._
here the list with the years appears once again to choose the year-to value.
after "=value..", a second values is chosen.

---- linereader line statuses
# 
# album=value _
# year=1960: _
  > status: adding an argument (name)
# album=_
# album="_
# album=value,_
  > status: adding an argument value
# year=1960:_
# year=:_
  > status: adding an argument to-value. the previous is a from-value, if there is one
# play _
  > status: added an argument setter

---- errors
# album="best of artist=david year=..1980
>>> unmatched quotes (quote count is odd)

# artist="david bowie"
# album=best artist="david bowie"
# album=best artist="david bowie"
# album=best artist="david bowie"



when the query is like this:
# album=best artist="david bowie"
the linereader must not allow to edit the album pattern
to do so, the user must delete the artist part first
this is the rule: when querying, write field argumenes in sequence, before any other argument. it is impossible to modify a field except for the last one. all arguments other then fields are written later.
the linereader can't move back to the previous argument! all previous arguments are settled.
the user must first delete the last argument and then edit the previous who becomes the last.
only the last argument can be modified.

the cursor can delete to the left, but
the cursor can move to the left only till this point:
# album=best artist="david bowie"
                     ^           

---- switch between sheets and windows ----

-- example
sheet is browser1, window is view
>  browser1/ [v]iew [p]roperties
              ^
press esc to choose another sheet
# {esc}
appears this list:
{list: new browser, settings, help}
{select: "new browser"}
a new browser has been created
>  browser2/ [v]iew [p]roperties
              ^
press esc
# {esc}
appears this list:
{list: browser1, new browser, settings, help}
{select: "browser1"}

-- parts of the screen --
sheet           contains the model
sections        the line with all section names and focus-keys
command line    where commands are written

-- swithing keys --
<f4>    swith between normal screen and alternate screen.
<:>     go to command line (switch to command-mode)
<esc>   exit from command line
<tab>   switch between sheet's windows

possibility to save:
1. the resulting playlist (a slice of sorted db indexes)
2. the query (the resulting playlist may be different)
if active values are present, the query must be saved like this:
# play artist=[Lucio Battisti] album=csar,[Il nostro caro angelo]

# save query lucio
alias.json:
   > "lucio": "play artist=[Lucio battisti] album=csar,[Il nostro caro angelo]"

save the playlist as "lucio":
# save playlist lucio

when field values are activated, the command:
# show active
prints a window with all the activated values for all fields.
> artist:  lucio
> album:   csar
> album:   il nostro caro angelo

when typing:
# show _
a contextual select-list shows all values:
   > artist
   > album

open a fields sheet with artist and album windows
# show artist,album
# {esc}
switch to sheet mode
    <tab>  // select the artist window
    <arrows> // select the value
    <a>  activate the value
artist value is active, album values are filtered
activate some album values
    <tab>  // select the album window
    <arrows>  // select the value
    <a>  activate the value
    <arrows>  // select the value
    <a>  activate the value
switch to command mode. window is album. find and activate album
    <:>  // command-mode
> artist={name} album={name, name}
# find live
filters the albums, pattern is "live"
the list of albums is filtered via find.
when find is active, arrows up and down select a value from the filtered list
enter activates the selected value
# {arrows}
# {enter}
> artist={name} album={name, name, name}
exited from find mode. printed all values (activated values on top).
enter pattern for composer
# composer=john
> artist={name} album={name, name, name} composer=john
{2} means: two values are selected
=john means: filter using this pattern
# album=best
use pattern, deactivate the values
> artist={name} album=best composer=john
user can select albums via pattern or via activated values. one method excludes the other.
album=best: in the album window, all values selected from pattern are not activated
the field windows exist mainly for the user to view all the values.

set pattern for composer
# play composer=brahms
some albums are activated. open fields window.
# show album,composer
albums for that composer are active.

---- when in sheet-mode ----

parsing is made as single-keys. 
    keypad, single chars...
    <f1> open the contextual command-list.
    <1> go to view 1.
    <s> go to settings...

switch to command-mode.
    <:>

-- when in command-mode --

parsing is made mainly as command lines.

command:
   # (view)
   # play
arguments:
   <field-name>=value,value
   <field-name>=min:max
   sort=<field-name>

command:
   # open
arguments:
   fields=<field-names>

command:
   # save 
arguments:
   list=<list-name>

command:
   # find
arguments:
   <pattern>

command:
   # new
creates a new view.
arguments are same as "play", plus:
   play  // play the list

command:
   # help
arguments:
   <help-page>

command:
   # keys

commands used when playing:
   # seek 
   # set speed
   # set volume

examples:
   # seek +120s
   # seek 2:30
   # seek 1h30

populate view 1.
# artist=battisti_
{ artist list: "lucio battisti" }
the use chooses to not select the item from the list. types space to end the argument value
# artist=battisti,_
that comma means: add another value to the same argument
{ artist list: all values }
# artist=battisti,dalla year=1968:1988 sort=year

word 'artist' is parsed as an argument name
   view[1] [s]ettings [h]elp
        ^

play the list directly.
# artist=lucio year=1968:1988 sort=year play
'play' is parsed as an argument
   view[1] [s]ettings [h]elp
        ^

v title=a:f

v title="i say","i love"
--> view title="i say","i love"
p
--> play title="i say","i love"
save query i-do
--> new alias i-do: play title="i say","i love"
stop
--> view title="i say","i love"

-- select 3 albums by an artist
# play artist=[Pink Floyd] album=[More],[Obscured by Clouds],[The Dark Side of The Moon]
# save playlist pink

-- same as above but using a different method
# new list pink
# add album=more
selection list:
  > album: More · Pink Floyd
  > First song · More · Pink Floyd
  > Second song · More · Pink Floyd
  > ...
select the album. all the album's songs are added to the list
# add album=obscured
idem

--

# play artist=pink title=run,here,"what do" [name=run]
# save query run
  > query 'run' saved as: play artist=pink title=run
# play artist=david,bill title=love
# save list love
  > list 'love' saved
modify the list...
# play run,love
  --> plays a temporary list which contains the 'david' list and the 'run' query
# play run

# play               play queries and playlists
   NAME,NAME         user entities (queries and playlists)
   artist=
   album=
   composer=
   year=
   title=
   sort=
   name=             set the query's name

# save
   query
      NAME
   list
      NAME

# queue
   NAME,NAME         add queries and lists at the end of the list

# add                add audiofiles at the end of the playlist
                     compose the query, show the selection window, multi-select
                     select audiofiles, albums, ...
# insert             insert audiofiles
                     same as add 

# show
   names             names of lists and queries
   properties           
   artist               
   album                
   composer
   year

# set
   speed
      VALUE
   volume
      VALUE
   repeat

-- mpv

# seek
   VALUE

-- music library, audiofiles

# db reload
reload from file system

# tagset dbindex=331 title="The Goldberg Variations"
