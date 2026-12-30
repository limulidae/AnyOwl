# The owl beside the clock, as a person finds it: in the taskbar, or behind the small arrow. For test/tray.mjs, with Windows PowerShell.
# powershell -File test/tray.ps1 count | press | menu | move | shut | names | screen '1920 1080 2' (its size, and steps from 100%), and for what is in the open menu: choose 'Pause all'
param([string]$do = 'count', [string]$name = 'AnyOwl')
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, System.Windows.Forms
Add-Type @'
using System; using System.Text; using System.Runtime.InteropServices; using System.Collections.Generic;
namespace Win {
  [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left, Top, Right, Bottom; }
  [StructLayout(LayoutKind.Sequential)] public struct Icon { public int Size; public IntPtr Window; public uint Id; public Guid Guid; }
  [StructLayout(LayoutKind.Sequential)] public struct Scale { public int Type, Size; public uint Low; public int High; public uint Source; public int Least, Now, Most; }
  public static class Mouse {
    // Limit ends this when Windows does not answer.
    public static void Limit() { var t = new System.Threading.Thread(() => { System.Threading.Thread.Sleep(50000); Console.Error.WriteLine("Windows does not answer"); Environment.Exit(3); }); t.IsBackground = true; t.Start(); }
    [DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr how);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern void mouse_event(uint what, int x, int y, uint data, IntPtr more);
    [DllImport("shell32.dll")] static extern int Shell_NotifyIconGetRect(ref Icon icon, out Rect rect);
    [DllImport("user32.dll")] static extern IntPtr FindWindowW([MarshalAs(UnmanagedType.LPWStr)] string kind, IntPtr name);
    [DllImport("user32.dll")] static extern IntPtr SendMessageW(IntPtr window, uint what, IntPtr a, IntPtr b);
    [DllImport("user32.dll")] static extern int GetMenuItemCount(IntPtr menu);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetMenuStringW(IntPtr menu, uint item, StringBuilder text, int room, uint how);
    [DllImport("user32.dll")] static extern uint GetMenuState(IntPtr menu, uint item, uint how);
    [DllImport("user32.dll")] static extern bool GetMenuItemRect(IntPtr window, IntPtr menu, uint item, out Rect rect);
    // Where the owl is, by what the system itself says; nothing when it has none.
    public static int[] Owl(long window) {
      var i = new Icon { Window = new IntPtr(window), Id = 7717 }; i.Size = Marshal.SizeOf(i); Rect r;
      return Shell_NotifyIconGetRect(ref i, out r) == 0 ? new[] { r.Left, r.Top, r.Right - r.Left, r.Bottom - r.Top } : null;
    }
    [DllImport("user32.dll")] static extern bool EnumDisplaySettingsW(IntPtr device, int which, byte[] mode);
    [DllImport("user32.dll")] static extern int ChangeDisplaySettingsW(byte[] mode, uint how);
    [DllImport("user32.dll")] static extern int GetDisplayConfigBufferSizes(uint what, out uint paths, out uint modes);
    [DllImport("user32.dll")] static extern int QueryDisplayConfig(uint what, ref uint paths, byte[] path, ref uint modes, byte[] mode, IntPtr none);
    [DllImport("user32.dll")] static extern int DisplayConfigGetDeviceInfo(ref Scale scale);
    [DllImport("user32.dll")] static extern int DisplayConfigSetDeviceInfo(ref Scale scale);
    public static string Screen(int wide, int high, int steps) {
      var m = new byte[220]; m[68] = 220; EnumDisplaySettingsW(IntPtr.Zero, -1, m);
      BitConverter.GetBytes(0x180000).CopyTo(m, 72); BitConverter.GetBytes(wide).CopyTo(m, 172); BitConverter.GetBytes(high).CopyTo(m, 176);
      int size = ChangeDisplaySettingsW(m, 0); System.Threading.Thread.Sleep(1500);
      uint n, k; GetDisplayConfigBufferSizes(2, out n, out k); var path = new byte[n * 72]; var mode = new byte[k * 64]; QueryDisplayConfig(2, ref n, path, ref k, mode, IntPtr.Zero);
      var s = new Scale { Type = -3, Size = 32, Low = BitConverter.ToUInt32(path, 0), High = BitConverter.ToInt32(path, 4), Source = BitConverter.ToUInt32(path, 8) };
      int read = DisplayConfigGetDeviceInfo(ref s); string was = s.Least + " " + s.Now + " " + s.Most;
      s.Type = -4; s.Size = 24; s.Least += steps; // From the smallest, which is 100%.
      return "size " + size + ", scale " + was + ", " + read + " " + DisplayConfigSetDeviceInfo(ref s);
    }
    [DllImport("user32.dll")] static extern IntPtr FindWindowExW(IntPtr parent, IntPtr after, [MarshalAs(UnmanagedType.LPWStr)] string kind, IntPtr name);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr window, out uint process);
    [DllImport("kernel32.dll")] static extern IntPtr OpenProcess(uint how, bool inherit, uint process);
    [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
    [DllImport("kernel32.dll")] static extern IntPtr VirtualAllocEx(IntPtr process, IntPtr at, IntPtr size, uint how, uint may);
    [DllImport("kernel32.dll")] static extern bool VirtualFreeEx(IntPtr process, IntPtr at, IntPtr size, uint how);
    [DllImport("kernel32.dll")] static extern bool ReadProcessMemory(IntPtr process, IntPtr at, byte[] into, IntPtr size, IntPtr read);
    // What an older taskbar shows, also what stayed there of a program that is gone. Its buttons say it only inside of Explorer.
    public static List<string> Older() {
      var all = new List<string>(); var bar = FindWindowExW(FindWindowW("Shell_TrayWnd", IntPtr.Zero), IntPtr.Zero, "TrayNotifyWnd", IntPtr.Zero);
      foreach (var on in new[] { FindWindowExW(bar, IntPtr.Zero, "SysPager", IntPtr.Zero), FindWindowW("NotifyIconOverflowWindow", IntPtr.Zero) }) {
        var tools = on == IntPtr.Zero ? on : FindWindowExW(on, IntPtr.Zero, "ToolbarWindow32", IntPtr.Zero); if (tools == IntPtr.Zero) continue;
        uint id; GetWindowThreadProcessId(tools, out id); var p = OpenProcess(0x38, false, id); var m = VirtualAllocEx(p, IntPtr.Zero, new IntPtr(4096), 0x1000, 4);
        for (int i = 0, n = (int)SendMessageW(tools, 0x418, IntPtr.Zero, IntPtr.Zero); i < n; i++) {
          var b = new byte[2000]; SendMessageW(tools, 0x417, new IntPtr(i), m); ReadProcessMemory(p, m, b, new IntPtr(32), IntPtr.Zero);
          if ((b[8] & 8) != 0) continue; // It is hidden.
          int long_ = (int)SendMessageW(tools, 0x44B, new IntPtr(BitConverter.ToInt32(b, 4)), m); ReadProcessMemory(p, m, b, new IntPtr(2000), IntPtr.Zero);
          all.Add(long_ > 0 ? Encoding.Unicode.GetString(b, 0, Math.Min(long_, 900) * 2) : "");
        }
        VirtualFreeEx(p, m, IntPtr.Zero, 0x8000); CloseHandle(p);
      }
      return all;
    }
    // What is in the menu that is open: the words, whether it can be pressed, and where.
    public static List<object[]> Menu() {
      var all = new List<object[]>(); var w = FindWindowW("#32768", IntPtr.Zero); if (w == IntPtr.Zero) return all;
      var m = SendMessageW(w, 0x1E1, IntPtr.Zero, IntPtr.Zero);
      for (uint i = 0; i < GetMenuItemCount(m); i++) {
        var t = new StringBuilder(300); GetMenuStringW(m, i, t, 300, 0x400); Rect r; GetMenuItemRect(IntPtr.Zero, m, i, out r);
        if (t.Length > 0) all.Add(new object[] { t.ToString(), (GetMenuState(m, i, 0x400) & 3) == 0, (r.Left + r.Right) / 2, (r.Top + r.Bottom) / 2 });
      }
      return all;
    }
  }
}
'@
[Win.Mouse]::Limit()
[Win.Mouse]::SetProcessDpiAwarenessContext([IntPtr](-4)) | Out-Null
if ($do -eq 'screen') { $n = $name -split ' '; [Win.Mouse]::Screen($n[0], $n[1], $n[2]); exit }
$root = [Windows.Automation.AutomationElement]::RootElement
$under = [Windows.Automation.TreeScope]::Descendants
function Window($class) { $root.FindFirst('Children', (New-Object Windows.Automation.PropertyCondition ([Windows.Automation.AutomationElement]::ClassNameProperty), $class)) }
function All($in) { if ($in) { $in.FindAll($under, [Windows.Automation.Condition]::TrueCondition) } }
function Click($e, $down, $up) {
  if ($e -is [array]) { $x, $y = $e } else { $r = $e.Current.BoundingRectangle; $x = $r.X + $r.Width / 2; $y = $r.Y + $r.Height / 2 }
  [Win.Mouse]::SetCursorPos([int]$x, [int]$y) | Out-Null; Start-Sleep -Milliseconds 300
  [Win.Mouse]::mouse_event($down, 0, 0, 0, 0); Start-Sleep -Milliseconds 80; [Win.Mouse]::mouse_event($up, 0, 0, 0, 0)
}
function Hidden { foreach ($c in 'TopLevelWindowForOverflowXamlIsland', 'NotifyIconOverflowWindow') { $w = Window $c; if ($w -and -not $w.Current.IsOffscreen) { return $w } } }
function Arrow { All (Window 'Shell_TrayWnd') | Where-Object { $_.Current.Name -match 'Show Hidden Icons|Notification Chevron' -or ($_.Current.ClassName -eq 'Button' -and $_.Current.Name -eq '') } | Select-Object -First 1 }
$arrow = Arrow
if ($do -ne 'choose' -and $do -ne 'names' -and $arrow -and -not (Hidden)) { Click $arrow 2 4; Start-Sleep -Milliseconds 1500 }
$owl = if ($do -eq 'choose') { 'AnyOwl' } else { $name }
function Owls { @(@(All (Window 'Shell_TrayWnd')) + @(All (Hidden)) | Where-Object { $_ -and $_.Current.Name -like "$owl*" -and $_.Current.ControlType.ProgrammaticName -match 'Button|ListItem' }) }
$owls = @(Owls)
function Placed { $owls | Where-Object { -not [double]::IsInfinity($_.Current.BoundingRectangle.X) } }
# What is behind the arrow may just have been closed.
if ($owls -and -not (Placed) -and $arrow) { Click $arrow 2 4; Start-Sleep -Milliseconds 1500; $owls = @(Owls) }
# An older taskbar does not say where a button is. Windows does.
$place = if (-not $owls -and $do -ne 'choose' -and (Test-Path "$env:ANYOWL_HOME\owl")) { [Win.Mouse]::Owl([long](Get-Content "$env:ANYOWL_HOME\owl")) }
$it = if ($owls) { Placed | Select-Object -First 1 } elseif ($place) { , @(($place[0] + $place[2] / 2), ($place[1] + $place[3] / 2)) }
switch ($do) {
  'count' { $older = @([Win.Mouse]::Older() | Where-Object { $_ -like 'AnyOwl*' }); if ($older -or $place) { "$($older.Count)"; $older; "at $place" } else { "$($owls.Count)"; $owls | ForEach-Object { "$($_.Current.Name) at $($_.Current.BoundingRectangle)" } } }
  'press' { Click $it 2 4 }
  'menu' { Click $it 8 16 }
  'move' { if ($it -isnot [array]) { $r = $it.Current.BoundingRectangle; $it = @(($r.X + $r.Width / 2), ($r.Y + $r.Height / 2)) }; Click @(($it[0] - 90), ($it[1] - 90)) 0 0; Click $it 0 0 } # The pointer comes anew, and rests on it.
  'choose' { # An item of the menu that is open.
    $all = [Win.Mouse]::Menu()
    $all | ForEach-Object { "[$($_[0])] $($_[1])" }
    $all | Where-Object { $_[0] -like $name } | Select-Object -First 1 | ForEach-Object { Click @($_[2], $_[3]) 2 4 }
  }
  'names' { @(All (Window 'Shell_TrayWnd')) + @(All (Hidden)) | Where-Object { $_ } | ForEach-Object { "$($_.Current.ControlType.ProgrammaticName) [$($_.Current.Name)] $($_.Current.ClassName) $($_.Current.BoundingRectangle)" } }
  'shut' { if (Hidden) { [Windows.Forms.SendKeys]::SendWait('{ESC}') } }
}
