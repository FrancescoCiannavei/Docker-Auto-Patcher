# TODOS

This is a list of all the things that need to be done.

- [x] Update the images
- [x] Allow custom build commands (psychos might use -f to specify the docker-compose or the --env-file to specify the env)
- [x] Add logs, users might want to know when the image was updated
- [ ] Add rollbacks, patches should not break the app but a update is a update, things might break
- [ ] Add notifications
- [ ] Also check if there's a new patch for a package (we'd have to build the feature for specific package manager, a hook that runs some bash seems the best idea, I could have some already existing bash scripts for npm, composer, go, cargo, pip and users could create their own scripts)
- [x] Create a makefile for compilation/testing/debugging
- [ ] Write tests/ask claude to write tests :D
- [x] Configure delve
- [ ] Write the docs :D
- [ ] Create a pullable docker image, if someone uses this app they have docker, a simple pull might be easier
