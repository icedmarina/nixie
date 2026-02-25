#!/usr/bin/env python3
## !! This Python script requires Python 3.10 or higher !!
import os
import sys
import subprocess
import platform
import shutil

def build_file(path, name, is_plugin):
    sub_dir = "plugins" if is_plugin else ""
    output_dir = os.path.join("build", sub_dir)
    os.makedirs(output_dir, exist_ok=True)

    ext = ".plugin" if is_plugin else ""
    output_path = os.path.join(output_dir, name + ext)

    env = os.environ.copy()
    env.update({
        "GOARCH": platform.machine(),
        "GOOS": platform.system().lower(),
        "CGO_ENABLED": "1"
    })

    cmd = ["go", "build", "-o", output_path]
    if is_plugin:
        cmd.append("-buildmode=plugin")

    cmd.append(path)
    result = subprocess.run(cmd, env=env, capture_output=True, text=True)

    if result.returncode != 0:
        print(f"Built [!]: {path}\nError: {result.stderr}")
    else:
        status = "plugin" if is_plugin else "exec"
        print(f"Built [*]: ({status}) {path} -> {output_path}")

def process_directory(folder):
    for root, dirs, files in os.walk(folder):
        for file in files:
            if file == "plugin.go":
                parent_dir_name = os.path.basename(root)
                file_path = os.path.join(root, file)
                build_file(file_path, parent_dir_name, True)

if __name__ == "__main__":
    if platform.system() == "Windows":
        print("Go plugins are not supported on Windows. Either use WSL(2) to use Nixie or wait until Go developers port it over.")
        sys.exit(1)

    if len(sys.argv) >= 2:
        match sys.argv[1]:
            case "clean":
                if os.path.exists("build"):
                    shutil.rmtree("build")

                    print("build directory cleaned.")
                    exit(0)
            case "compile":
                if len(sys.argv) < 4:
                    print("Usage: python[3] build.py compile <path> <name>")
                    exit(1)

                file = sys.argv[2]
                name = sys.argv[3]

                build_file(file, name, True)
                exit(0)
            case "run":
                build_file("./cmd/nixie/main.go", "main", False)
                process_directory("plugins")

                subprocess.run([
                    "./build/main"
                ])

                exit(0)
            case _:
                print("Unknown option")
                exit(1)

    build_file("cmd/nixie/main.go", "main", False)
    process_directory("plugins")
