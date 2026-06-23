package com.portwatch;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

import java.awt.Desktop;
import java.net.URI;

@SpringBootApplication
public class PortWatchApplication {

    public static void main(String[] args) {
        SpringApplication.run(PortWatchApplication.class, args);
        openBrowser();
    }

    private static void openBrowser() {
        try {
            if (Desktop.isDesktopSupported()) {
                Desktop.getDesktop().browse(new URI("http://localhost:8080"));
            }
        } catch (Exception ignored) {
            // Sem GUI disponível: o usuário abre manualmente.
        }
    }
}
