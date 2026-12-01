# Indigo Man - Custom Search on Man Pages

I've been meaning to have a look into how indexes work when it comes to search.
This and how Google search progressively gets worse, and now I have friends
paying money for Kagi search. So how hard is it to do search?

Well first I'll need something to search, in comes the good old man pages.
Specifically the MacOSX SDK man pages as there are plenty of pages to test on:

```
/Library/Developer/CommandLineTools/SDKs/MacOSX.sdk/usr/share/man
```

I'm not commiting this to the repo, if for whatever reason you want to run this
you'll have to do it on a Mac with `xcode-select --install` ran to get the
Command Line Tools installed.
