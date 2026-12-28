---
id: TASK-109
title: 'Release: binari anche per macOS e Windows'
status: Done
created_date: '2026-12-26T15:42:47Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: le release pubblicano solo i binari Linux; chi usa Notturno in locale su Mac o Windows deve compilare. Aggiungere i binari per macOS e Windows (x86-64 e ARM64) al workflow di release.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.yml compila e pubblica anche notturno_darwin_* e notturno_windows_*.exe, con i checksum
- [x] #2 il README dice come installarli
- [x] #3 alla prossima release i file ci sono davvero
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: release.yml compila linux, darwin e windows per amd64 e arm64 (CGO_ENABLED=0), con .exe per Windows e checksums.txt su tutti; l'aggiornamento automatico cerca il suo file per nome, quindi le righe in più non lo toccano. Le sei compilazioni provate in locale. Il terzo criterio (i file ci sono davvero) si verifica solo alla prossima release. Non provato: avviare il binario su Windows; su macOS un binario scaricato va sbloccato la prima volta (scritto nel README).

26/12: verificato con la release v0.3.86: su GitHub ci sono notturno_darwin_amd64, notturno_darwin_arm64, notturno_linux_amd64, notturno_linux_arm64, notturno_windows_amd64.exe, notturno_windows_arm64.exe e checksums.txt. I test delle parti solo-server sono passati su Linux.
<!-- SECTION:NOTES:END -->
