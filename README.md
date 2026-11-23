# Docker-Auto-Patcher

> [!WARNING]
> This project is a work in progress. Features may be incomplete, and behavior may change without notice.

This app is a centralized hub to keep your docker images up to date.

When php2shell dropped the php team said people could expect their php based apps to be hacked within 15 minutes of the exploit being published.

This app checks every 15 minutes (customizable in the [config.json ](./config.json)file) if a new docker image is available for your projects, then it pulls it and rebuilds the container. **It rebuilds only if a new version of that image is found**.

You need to pin the major and minor verion of the image you want to use, don't pin a patch and the app will only check for patches.
