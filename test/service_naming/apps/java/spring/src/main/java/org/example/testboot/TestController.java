package org.example.testboot;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class TestController {
    @GetMapping("/payment-service/")
    public String paymentService() {
        return "Hello world";
    }
}
