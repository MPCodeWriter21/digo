Output tmp/media/out/digo-demo-silent.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#0b1017", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Set Framerate 30
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/digo-dark.toml Q:/_demo"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/

# Explorer: directory sizes, preview, movement.
Sleep 1s
Type "z"
Sleep 1s
Type "j"
Sleep 300ms
Type "j"
Sleep 300ms
Type "j"
Sleep 1500ms

# Overview.
Type "2"
Sleep 1s
Type "s"
Sleep 4s

# Duplicates.
Type "3"
Sleep 1s
Type "s"
Sleep 4s
Type "j"
Sleep 300ms
Type "j"
Sleep 800ms

# Temp files.
Type "4"
Sleep 1s
Type "s"
Sleep 3s

# Statistics.
Type "5"
Sleep 1s
Type "s"
Sleep 3s

# Theme picker preview.
Type "6"
Sleep 1s
Enter
Sleep 1s
Type "G"
Sleep 1200ms
Escape
Sleep 800ms

# CLI.
Type "q"
Sleep 1s
Type "Q:/digo.exe -c overview Q:/_demo"
Enter
Sleep 6s
