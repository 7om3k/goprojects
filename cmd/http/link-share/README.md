# Link Share
Keep your links in one place and share them with your friends.

## Development Setup

### Required env parameters

Type on Mac or Linux:
```
export LINK_SHARE_POSTGRES_PASSWORD=mysecretpassword
```

on Windows (not tested)
```
C:\Users\your-user-name\data-access> set LINK_SHARE_POSTGRES_PASSWORD=mysecretpassword
```

### Development env
#### Run the app
NOTE: As the application is developed on Mac you probably need to change owner of all the files so you can execute them.

In order to run the app in development mode run the command bellow inside project root directory:

```
docker compose -f ./build/link-share/dev/docker-compose.yaml up --build -d
```

Without building images again:

```
docker compose -f ./build/link-share/dev/docker-compose.yaml up -d
```

#### Stop the app

To stop containers without volumes cleanup (initial database scrips will not run next time you run the container) simply run:

```
docker compose -f ./build/link-share/dev/docker-compose.yaml down
```

To stop containers along with volumes cleanup (initial database scrips will run again next time you run the container) simply run:

```
docker compose -f ./build/link-share/dev/docker-compose.yaml down -v
```