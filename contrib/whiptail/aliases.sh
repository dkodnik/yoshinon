# Use yoshinon as a drop-in replacement for dialog/whiptail in interactive
# shells.  Installed by "make install-aliases".
#
# This only affects shells that source this file; non-interactive scripts keep
# using the system commands.  Use "make install-compat" to replace the
# commands for scripts as well.
if command -v yoshinon-wrapper >/dev/null 2>&1; then
    alias dialog='yoshinon-wrapper'
    alias whiptail='yoshinon-wrapper'
fi
