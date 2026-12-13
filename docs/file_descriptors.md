# File descriptors

These are my notes of how I understand file descriptors in Unix.

Each file descriptor in Unix has a unique integer representation of an opened file. The two commonly known ones are:

* 1 - standard out
* 2 - standard error

But we can have more, and as we open more files, these get assigned by the OS with unique integers like 3, 4, 5 etc.

**The kernel manages per process:**

descriptor_array = [...] (or a descriptor table)

Each index in here is "File Descriptor" as you know it, which is a non-negative integer (right?). So the kernel will start to assign the lowest available non-negative integers when opening a file, thats why we see when the shell first starts:

* 0 -> stdin
* 1 -> stdout
* 2 -> stderr

The kernel holds a **pointer** in this array (so for each index position -> pointer), to a shared **open file description** (in the kernels open file table - separate). The **open file description** when dereferenced will hold information: 

* Tracking file offsets
* access modes of the file

## Per Process

* The integer representation of a file descriptor is unique per process - and is non-negative 0, 1, 2, 3 etc
* Two different processes can share the same file descriptor integer (say 3) but both be pointing to two different files
* A file can be more than your typical file on disk: In Unix this can be socket, pipes, terminals (TTYs) and device nodes



## Diagram                             
                                       --- 1 stdout --> Terminal 
                                      |
[keyboard] --- 0 stdin ---> [process]-|
                                      |
                                       --- 2 stderr --> Terminal


## Why 0, 1 and 2 are already "Open" files

* Convention + Inheritance - When you open a shell, this automatically sets up 0 to be stdin, 1 to be stdout and 2 to be stderr
* When your shell spawns a subprocess - it will inherit this and also set the same file descriptor integers. Note - this is where we can have the same integer representation of the open files, but in a subprocess we don't worry about collisions.


## How redirecting works `1>` and `2>`

* When you see something like `cmd 1> output.txt` it first creates or truncates the file and then points the file descriptor 1 to that file before executing `cmd`. This way anything `cmd` writes to stdout gets written directly to output.txt instead

* `2>` does a similar thing, but standard errors would be written directly to file
