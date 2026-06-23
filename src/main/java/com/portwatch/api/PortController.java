package com.portwatch.api;

import com.portwatch.domain.PortEntry;
import com.portwatch.domain.PortScanner;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api")
public class PortController {

    private final PortScanner scanner;

    public PortController(PortScanner scanner) {
        this.scanner = scanner;
    }

    @GetMapping("/ports")
    public List<PortEntry> ports() {
        return scanner.scan();
    }

    @GetMapping("/os")
    public Map<String, String> os() {
        return Map.of("os", System.getProperty("os.name", "unknown"));
    }

    @PostMapping("/kill/{pid}")
    public ResponseEntity<Map<String, Object>> kill(@PathVariable long pid) {
        boolean ok = scanner.killProcess(pid);
        return ResponseEntity.ok(Map.of("pid", pid, "killed", ok));
    }
}
