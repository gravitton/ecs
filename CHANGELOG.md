# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).


## [Unreleased](https://github.com/gravitton/ecs/commits/main)

### Added
- `World`, a set of entities, from `NewWorld`, with `New`, `Delete`, `Contains` and `Len`
- `Entity`, a handle of the index of its slot and the generation of the slot, so a handle to a deleted entity is stale, plain data printed by `String` as its index and generation, the slot deleted last reused first
