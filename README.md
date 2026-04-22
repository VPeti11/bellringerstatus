# Bellringer Állapot

Egy könnyű, valós idejű dashboard, amely a következő csengésig hátralévő időt jeleníti meg egy távoli csengővezérlő rendszerből.

---

## Áttekintés

A rendszer egy távoli csengőrendszerhez csatlakozik, és egy modern, teljes képernyős webes felületen mutatja az élő visszaszámlálást.

A rendszer:

* Lekéri az adatokat a `/api/status` végpontról a csengővezérlőből
* Egyetlen backend folyamatban összesíti az adatokat
* Hatékonyan szolgál ki több klienst
* Valós idejű, animált visszaszámlálást jelenít meg

---

## Architektúra

```
Bell System (172.16.2.22)
        ↑
   HTTP lekérdezés (1s)
        ↓
 NextRing Server (:2233)
        ↓
   Böngésző kliensek
```

* Egyetlen upstream kapcsolat a túlterhelés elkerülésére
* Megosztott polling ciklus minden kliens számára
* Valós idejű UI frissítés

---

## Funkciók

* Élő visszaszámlálás megjelenítése
* Simán animált, mozgó gradiens háttér
* Teljes képernyős, reszponzív felület
* Hatékony, egyetlen forrásból történő lekérdezés
* Több kliens támogatása
* Minimális késleltetés

---

## Konfiguráció

Szerkeszd a `main.go` fájlban:

```
baseURL  = "http://IP:80"
username = "admin"
password = "your_password"
```

---

## Futtatás

Először módosítsd a fájlt a saját adataiddal, majd futtasd:

```
go build main.go
```

Ezután nyisd meg:

```
http://localhost:2233
```

---

## Systemd szolgáltatás

Szolgáltatásként futtatás:

```
/etc/systemd/system/nextring.service
```

```
[Unit]
Description=NextRing UI
After=network.target

[Service]
ExecStart=/usr/bin/nextring
Restart=always
User=root

[Install]
WantedBy=multi-user.target
```

Engedélyezés és indítás:

```
sudo systemctl enable nextring
sudo systemctl start nextring
```

---

## Megjegyzések

* A rendszer egyetlen polling ciklust használ a csengővezérlő túlterhelésének elkerülésére
* A böngésző kliensek könnyű push jellegű frissítéseket kapnak
* Kifejezetten falikijelző / kiosk mód használatra készült

---

## Licenc

GPLv3



# Bellringer Status

A lightweight real-time dashboard for displaying the remaining time until the next bell/ring event from a remote bell controller system.

## Overview

It connects to a remote bell system and displays a live countdown in a modern full-screen web interface.

The system:
- Polls `/api/status` from the bell controller
- Aggregates data in a single backend process
- Serves multiple clients efficiently
- Displays a real-time animated countdown UI

## Architecture

```

Bell System (172.16.2.22)
↑
HTTP polling (1s)
↓
NextRing Server (:2233)
↓
Browser clients

````

- Single upstream connection to avoid overload
- Shared polling loop for all clients
- Real-time UI updates

## Features

- Live countdown display
- Smooth animated gradient background
- Full-screen responsive UI
- Efficient single-source polling
- Multi-client support
- Minimal latency updates

## Configuration

Edit credentials in `main.go`:

```
baseURL  = "http://IP:80"
username = "admin"
password = "your_password"
````

## Run

First modify the file using your credentials then run

go build main.go

Then open:

```
http://localhost:2233
```

## Systemd Service

Run as a service:

```
/etc/systemd/system/nextring.service
```

```
[Unit]
Description=NextRing UI
After=network.target

[Service]
ExecStart=/usr/bin/nextring
Restart=always
User=root

[Install]
WantedBy=multi-user.target
```

Enable:

```
sudo systemctl enable nextring
sudo systemctl start nextring
```

## Notes

* The system uses a single polling loop to avoid overloading the bell controller.
* Browser clients receive updates through a lightweight push mechanism.
* Designed for wall displays / kiosk mode usage.

## License

GPLv3
