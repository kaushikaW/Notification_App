package com.kau.authService.auth.dto.response;

import lombok.Builder;
import lombok.Getter;
import lombok.Setter;

import java.util.Set;

@Getter
@Setter
@Builder
public class UserInfoResponse {

    private Long id;

    private String username;

    private String email;

    private Set<String> roles;
}