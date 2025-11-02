## Golang with javascript frontend development

This project intention is to be flexible for devs to work 
 on both mixed frontend and backend in parallel
 - there are two projects
    - ProjectRoot 'golang project'
    - ProjectRoot/frontend 'javascript react project' 

It uses golang backend with two routes /api (for json responses) and /web (for html responses)
The frontend is react app created with create-react-app (react is not mandatory , you can use any SSG frontend generator )


Backend server is running at http://localhost:8080  and  have routes:
1. / - returns main index.html and static files from `frontend/dist`
2. /api - returns json responses from golang
3. /web - serves the dynamic html from golang


## Working (local development)
1. Development on both projects is done with 
  - Starting go backend  `APP_ENV="development" go run main.go` open page at  `http://localhost:8080` 
  - Starting frontend in development mode  `npm run dev` 

 Now requests are proxied from 8080 port to 5173 frontend 
 so you can access frontend via backend url. Every change you do in frontend instantly 
 displays on browser. No need to open frontend's url. 
Also you gan debug golang code and react in parallel.


2. Static built frontend 
    `npm run build`  , after this you can start backend without development `go run main.go`.
    Now static files are served in backend. 


## Production build 
Production build is made with embedding react static files into 
the golang binary using embed package , so deploying application is
easier as single binary file. 

To build the frontend for production:
1. `cd frontend`
2. `npm run build` This will create the static files inside frontend/dist
3. build binary with `go build -o bin/binFileName` , 
     building project for production means starting go build without environment variable.
     

## To do 
- Main application backend domain and port  environment variables  `http://domain.com:{port}`




