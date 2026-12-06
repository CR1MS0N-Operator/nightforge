# Sourced last from ~/.bashrc (and ~/.zshrc). System directories first, then
# the user-writable tool directories in their existing order; duplicates and
# directories that do not exist are dropped. A file planted in ~/.local/bin,
# ~/.bun/bin or a shim directory can then no longer shadow a system command.
_nf_path=/usr/local/sbin:/usr/local/bin:/usr/bin
_nf_rest=$PATH
while [ -n "$_nf_rest" ]; do
  _nf_dir=${_nf_rest%%:*}
  case $_nf_rest in *:*) _nf_rest=${_nf_rest#*:} ;; *) _nf_rest= ;; esac
  case ":$_nf_path:" in *":$_nf_dir:"*) continue ;; esac
  [ -d "$_nf_dir" ] && _nf_path=$_nf_path:$_nf_dir
done
export PATH=$_nf_path
unset _nf_path _nf_rest _nf_dir
