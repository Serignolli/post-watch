package com.portwatch.adapter;

import com.portwatch.domain.PortScanner;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration
public class ScannerConfig {

    @Bean
    public PortScanner portScanner() {
        String os = System.getProperty("os.name", "").toLowerCase();
        if (os.contains("win")) {
            return new WindowsPortScanner();
        }
        if (os.contains("mac") || os.contains("darwin")) {
            return new MacPortScanner();
        }
        return new LinuxPortScanner();
    }
}
