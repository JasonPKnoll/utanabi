# The iPhone share sheet

Utanabi can sit in the iPhone share sheet, so a song shared from Spotify or YouTube opens the server's song search with
its link, which finds its lyrics and, once added, gives the song that track or video. A web page can't add itself to
the iOS share sheet (Safari has no Web Share Target), so it's an Apple shortcut, **Add to Utanabi**.

For the people who use a server it's one tap: Settings, then **Share to Utanabi**, then **Add to the share sheet**,
which opens the Shortcuts app at **Add Shortcut**. After that it's in every app's share sheet: in Spotify, Share, then
More, then Add to Utanabi.

## Making the shortcut, once per server

The Admin page has these steps with screenshots, under **Server**, then **Share-sheet shortcut**
(`frontend/src/screens/ShortcutGuide.svelte`), with this server's own share address to copy, and whether the server
has the shortcut's link yet. The screenshots show `https://utanabi.example.com/` where the address goes.

An admin makes the shortcut once, on an iPhone, and gives the server its iCloud link. iOS opens only shortcuts Apple
has signed, and sharing one through iCloud is how Apple signs it.

1. In the **Shortcuts** app, tap **+** for a new shortcut, and name it **Add to Utanabi** (tap the name at the top).
2. Tap **ⓘ** (Details), turn on **Show in Share Sheet**, and set what it receives to **URLs**, **Text**, **Rich
   Text**, and **Safari Web Pages**. Set **If there's no input** to **Stop and Respond**.
3. Add the action **Get URLs from Input**, with **Shortcut Input**, so a link shared inside text (as some apps send
   it) comes out alone.
4. Add the action **URL Encode**, with **URLs** (the step before) as what it encodes.
5. Add the action **Open URLs**. In its URL, type the server's address with `/?share=` after it, such as
   `https://utanabi.example.com/?share=`, then tap the variable bar's **URL Encoded Text** to put it at the end.
6. Tap **Done**. Touch and hold the shortcut, then **Share**, then **Copy iCloud Link**.
7. Set the link as `UTANABI_SHORTCUT_LINK` where the server reads its settings (`.env`), and restart the server.

Settings then shows **Share to Utanabi** to everyone signed in. The link holds only the shortcut, which holds only the
server's address; it sends nothing anywhere but to that address, in Safari. A new address means a new shortcut.

## How a shared link gets in

The shortcut opens `<server>/?share=<the shared link>`. The app turns that into the song search for it,
`#/search?q=<the link>` (`sharedHref` in `frontend/src/lib/route.ts`), and takes it out of the address, so a reload
doesn't run it again. The search screen runs the search in its address on arrival, and a YouTube or Spotify link is
looked up as a song, as one pasted into the field is (`frontend/src/lib/links.ts`).

The link rides in the query, not after `#`: a shortcut that opened `#/search?q=<link>` left Utanabi with an empty
search on an iPhone, and a link after `#` never reaches the server, so there was no telling why. The query does, so the shared link (a public song or
video link) shows in a reverse proxy's or tunnel's request log, as any address does; the app itself doesn't log it.
`#/search?q=<query>` still works, for links made by hand.

On Android, an installed web app could take shares itself (Web Share Target); Utanabi has no web app manifest yet.
