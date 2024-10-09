## re-exec

When hooking into process execution - re-exec mechanism basically can be used to restart the process with new values injected by the executor.

e.g. 
```c
   append_env(envp, "LD_PRELOAD", "/path/to/dot_net_tracer.so");
   append_env(envp, "_injection_guard", "");
   execve(argv[0], argp, envp);
```


### edgecases of re-exec 

#### when we attempt to execute argv[0] might not be available for executions
  1. executable might have been removed inbetween when the application started executing and the point we try to re-eec
  2. executable might've been called via fexecve(2)
  3. permissions required for the execution might-ve been dropped (e.g. what about `sudo /bin/somebin` ?)
  4. argv[0] can be made bogus / renamed  e.g. someone calls execve manually and sets different agrv[0] than the actual path
 
