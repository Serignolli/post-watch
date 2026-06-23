package com.portwatch.adapter;

import com.portwatch.domain.PortEntry;
import com.portwatch.domain.PortScanner;

import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Linux: usa "ss -tulpanH" (TCP+UDP, listening+conexões, com PID/processo).
 * Linhas de exemplo:
 *   tcp LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:(("sshd",pid=812,fd=3))
 */
public class LinuxPortScanner implements PortScanner {

    private static final Pattern PROC =
            Pattern.compile("\\(\\(\"([^\"]+)\",pid=(\\d+)");

    @Override
    public List<PortEntry> scan() {
        List<PortEntry> result = new ArrayList<>();

        for (String line : CommandRunner.run("ss", "-tulpanH")) {
            String[] cols = line.trim().split("\\s+");
            if (cols.length < 5) {
                continue;
            }
            String proto = cols[0].toUpperCase();          // tcp / udp
            String state = "udp".equalsIgnoreCase(cols[0]) ? "" : cols[1];
            String localCol = cols[4];
            String remoteCol = cols.length > 5 ? cols[5] : "";

            String[] local = splitHostPort(localCol);
            String[] remote = splitHostPort(remoteCol);

            Long pid = null;
            String name = "?";
            Matcher m = PROC.matcher(line);
            if (m.find()) {
                name = m.group(1);
                pid = parseLong(m.group(2));
            }

            result.add(new PortEntry(
                    proto,
                    local[0],
                    parseInt(local[1]),
                    remote[0],
                    parseIntOrNull(remote[1]),
                    state,
                    pid,
                    name,
                    isExposed(local[0])
            ));
        }
        return result;
    }

    @Override
    public boolean killProcess(long pid) {
        return CommandRunner.runForExit("kill", "-9", String.valueOf(pid)) == 0;
    }

    private static String[] splitHostPort(String hostPort) {
        int idx = hostPort.lastIndexOf(':');
        if (idx < 0) {
            return new String[]{hostPort, ""};
        }
        String host = hostPort.substring(0, idx).replace("[", "").replace("]", "");
        return new String[]{host, hostPort.substring(idx + 1)};
    }

    private static boolean isExposed(String host) {
        return host.equals("0.0.0.0") || host.equals("*") || host.equals("::");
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
