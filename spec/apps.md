# Apps in a repository

A person can install your app from AnyOwl's own page. They press **Add an app**, then **Install an app**, and enter the address of your repository on GitHub. For this, your repository needs two things:

1. A file named `anyowl.json` in its top folder. It names your apps.
2. A release on GitHub that holds the files of these apps.

```json
{
  "apps": [
    {
      "name": "Tea timer",
      "about": "Tells you when your tea is ready",
      "files": {
        "windows": "Tea-timer.exe",
        "mac": "Tea-timer-Mac.zip",
        "linux-x64": "Tea-timer-x64.tar.gz",
        "linux-arm64": "Tea-timer-arm64.tar.gz"
      }
    }
  ]
}
```

| | |
| --- | --- |
| `name` | What the person reads. At most 40 characters. No two apps in the file have the same name, and an app keeps its name: another name is another app. |
| `about` | One short line on what the app does. At most 80 characters. |
| `files` | One file for each system. Leave out a system for which there is no file. |

The names of the systems are `windows`, `mac` and `linux`. Add `-x64` or `-arm64` if the file is only for computers with that kind of processor. A PC with an ARM processor takes `windows-x64` if there is nothing else, because Windows can run it.

Each value in `files` is the exact name of a file in the release. AnyOwl takes the newest release that is not a pre-release, and reads `anyowl.json` as it was at the tag of that release. So the list and the files always belong together.

## The files

Each file is the app itself, ready to run. It is not an installer, because AnyOwl puts it into a folder of its own and takes the whole folder away when the person removes the app. It needs no administrator.

| System | File |
| --- | --- |
| Windows | An `.exe` |
| Mac | A `.zip` with one `.app` in it, for macOS 13 and newer |
| Linux | A `.tar.gz` with one program in it, or the program alone. It has the right to be run. |

Text files, such as a licence, may lie beside the app in the `.zip` and the `.tar.gz`.

If the person opens your app while it runs, bring its window or page to the front instead of starting a second one. The AnyOwl page has a button for this.

## Where the person finds it

AnyOwl puts the app where the system lists programs: in the Start menu on Windows, in the **Applications** folder of the person's home folder on a Mac, and in the menu of a Linux desktop. On Linux, a `.png` or `.svg` that lies beside the program is its icon. The AnyOwl page shows whether the app is open and has a button that opens it. When the person removes the app, all of this goes with it.

## What the person sees

If the file names one app, there is nothing to choose. If it names more, the person ticks the ones they want. Before anything is downloaded, AnyOwl says whose repository it is and that AnyOwl has not checked the app. Then the person presses **Install**, or does not.

Nothing runs until the person opens it. AnyOwl compares each file with the checksum that GitHub gives for it. Windows and macOS check the app as they check every download, and AnyOwl does not switch that off or go round it. A Mac opens an app only if Apple has notarized it. Windows warns the person about an app that it does not know, and less so if you sign it.

An installed app has no more rights than any other. It [asks for permission](../spec/README.md#1-connect-once) the first time it wants an answer.
