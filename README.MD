Start
```
/sreampad/cmd/controller> go run .
/streamPad/frontend> npm run dev
```

Api

GET /api/processes > json           #all processes on PC
```
pid:        int
name:       string
exe:	    string
cpu:	    int
memory:	    int
title:	    string
hasWindow:  bool
```

GET /api/applications > json        #all apps on PC (process with window)
```
pid:        int
name:       string
exe:	    string
cpu:	    int
memory:	    int
title:	    string
hasWindow:  bool
```

POST /api/process/*:pid*/minimize   #minimize app by pid

POST /api/process/*:pid*/restore    #restore app by pid

POST /api/process/*:pid*/close        #close app by pid

POST /api/process/*:pid*/focus        #focus on the window