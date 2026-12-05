#import "PTIconLoader.h"

@implementation PTIconLoader {
    NSCache *_memory;
    NSURL *_dir;
    NSMutableDictionary *_waiting;   // URL string -> NSMutableArray of done blocks
    NSURLSession *_session;
}

+ (instancetype)shared {
    static PTIconLoader *l;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ l = [self new]; });
    return l;
}

- (instancetype)init {
    if ((self = [super init])) {
        _memory = [NSCache new];
        NSURL *caches = [[NSFileManager.defaultManager URLsForDirectory:NSCachesDirectory inDomains:NSUserDomainMask] firstObject];
        _dir = [caches URLByAppendingPathComponent:@"icons" isDirectory:YES];
        [NSFileManager.defaultManager createDirectoryAtURL:_dir withIntermediateDirectories:YES attributes:nil error:nil];
        _waiting = [NSMutableDictionary dictionary];
        NSURLSessionConfiguration *c = [NSURLSessionConfiguration ephemeralSessionConfiguration];
        c.timeoutIntervalForRequest = 30;
        _session = [NSURLSession sessionWithConfiguration:c];
    }
    return self;
}

// apps/<bundle>/<build>.png -> "<bundle>-<build>.png" (both validated by the portal: no slashes)
- (NSURL *)fileFor:(NSURL *)url {
    NSArray *parts = url.pathComponents;
    if (parts.count < 2) return nil;
    NSString *name = [NSString stringWithFormat:@"%@-%@", parts[parts.count - 2], parts.lastObject];
    if ([name containsString:@"/"] || [name hasPrefix:@"."]) return nil;
    return [_dir URLByAppendingPathComponent:name];
}

- (UIImage *)iconFor:(NSURL *)url done:(void (^)(UIImage *))done {
    NSString *key = url.absoluteString;
    UIImage *img = [_memory objectForKey:key];
    if (img) return img;
    NSURL *file = [self fileFor:url];
    NSData *d = file ? [NSData dataWithContentsOfURL:file] : nil;
    img = d ? [UIImage imageWithData:d scale:UIScreen.mainScreen.scale] : nil;
    if (img) {
        [_memory setObject:img forKey:key];
        return img;
    }
    NSMutableArray *waiting = _waiting[key];
    if (waiting) { [waiting addObject:[done copy]]; return nil; }
    _waiting[key] = [NSMutableArray arrayWithObject:[done copy]];
    __weak PTIconLoader *me = self;
    [[_session dataTaskWithURL:url completionHandler:^(NSData *data, NSURLResponse *response, NSError *error) {
        NSInteger status = [response isKindOfClass:[NSHTTPURLResponse class]] ? ((NSHTTPURLResponse *)response).statusCode : 0;
        UIImage *loaded = status == 200 && data ? [UIImage imageWithData:data] : nil;
        UIImage *decoded = [loaded imageByPreparingForDisplay] ?: loaded;   // decoded off the main thread
        dispatch_async(dispatch_get_main_queue(), ^{ [me loaded:decoded data:data key:key file:file]; });
    }] resume];
    return nil;
}

- (void)loaded:(UIImage *)img data:(NSData *)data key:(NSString *)key file:(NSURL *)file {
    NSArray *waiting = _waiting[key];
    [_waiting removeObjectForKey:key];
    if (!img) return;   // asked again the next time a view shows it
    [_memory setObject:img forKey:key];
    if (file) [data writeToURL:file atomically:YES];
    for (void (^done)(UIImage *) in waiting) done(img);
}

@end
