package com.portwatch.adapter;

import com.portwatch.domain.PortEntry;
import com.portwatch.domain.PortScanner;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Windows: usa "netstat -ano" para portas+PID e "tasklist" para PID -> nome.
 */
public class WindowsPortScanner implements PortScanner {

    @Override
    public List<PortEntry> scan() {
        Map<Long, String> pidToName = loadProcessNames();
        List<PortEntry> result = new ArrayList<>();

        for (String line : CommandRunner.run("netstat", "-ano")) {
            String trimmed = line.trim();
            if (!trimmed.startsWith("TCP") && !trimmed.startsWith("UDP")) {
                continue;
            }
            String[] cols = trimmed.split("\\s+");
            // TCP:  proto  local  remote  state  pid
            // UDP:  proto  local  remote(*:*)  pid
            boolean tcp = cols[0].startsWith("TCP");
            if (tcp && cols.length < 5) {
                continue;
            }
            if (!tcp && cols.length < 4) {
                continue;
            }

            String protocol = cols[0];
            String[] local = splitHostPort(cols[1]);
            String[] remote = splitHostPort(cols[2]);
            String state = tcp ? cols[3] : "";
            Long pid = parseLong(tcp ? cols[4] : cols[3]);

            String host = local[0];
            int port = parseInt(local[1]);
            Integer remotePort = parseIntOrNull(remote[1]);

            result.add(new PortEntry(
                    protocol,
                    host,
                    port,
                    remote[0],
                    remotePort,
                    state,
                    pid,
                    pid == null ? "?" : pidToName.getOrDefault(pid, "?"),
                    isExposed(host)
            ));
        }
        return result;
    }

    @Override
    public boolean killProcess(long pid) {
        return CommandRunner.runForExit("taskkill", "/F", "/PID", String.valueOf(pid)) == 0;
    }

    private Map<Long, String> loadProcessNames() {
        Map<Long, String> map = new HashMap<>();
        // "tasklist /FO CSV /NH" -> "Image Name","PID",...
        for (String line : CommandRunner.run("tasklist", "/FO", "CSV", "/NH")) {
            String[] parts = line.split("\",\"");
            if (parts.length < 2) {
                continue;
            }
            String name = parts[0].replace("\"", "").trim();
            Long pid = parseLong(parts[1].replace("\"", "").trim());
            if (pid != null) {
                map.put(pid, name);
            }
        }
        return map;
    }

    private static String[] splitHostPort(String hostPort) {
        int idx = hostPort.lastIndexOf(':');
        if (idx < 0) {
            return new String[]{hostPort, ""};
        }
        return new String[]{hostPort.substring(0, idx), hostPort.substring(idx + 1)};
    }

    private static boolean isExposed(String host) {
        return host.equals("0.0.0.0") || host.equals("::") || host.equals("[::]") || host.equals("*");
    }

    private static Long parseLong(String s) {
        try {
            return Long.parseLong(s.trim());
        } catch (Exception e) {
            return null;
        }
    }

    private static int parseInt(String s) {
        try {
            return Integer.parseInt(s.trim());
        } catch (Exception e) {
            return -1;
        }
    }

    private static Integer parseIntOrNull(String s) {
        try {
            return Integer.parseInt(s.trim());
        } catch (Exception e) {
            return null;
        }
    }
}
