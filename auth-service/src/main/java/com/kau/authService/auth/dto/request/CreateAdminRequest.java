package com.kau.authService.auth.dto.request;

import lombok.Getter;
import lombok.Setter;

@Getter
@Setter
public class CreateAdminRequest {

    private String username;

    private String email;

    private String password;
}